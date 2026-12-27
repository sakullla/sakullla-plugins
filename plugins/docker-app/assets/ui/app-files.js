// docker-app workspace file browser, inline editor, binary detail card & chunked transfers.
const mountAppFiles = () => {
  const template = document.querySelector("#app-files-template");
  if (!template || !filesPanel) {
    return {
      bind() {},
      unbind() {},
      confirmLeave: () => true,
      discard() {},
    };
  }
  if (!filesPanel.querySelector(".app-files")) {
    filesPanel.replaceChildren(template.content.cloneNode(true));
  }
  const section = filesPanel.querySelector(".app-files") || filesPanel;
  const filesStatus = section.querySelector("#files-status");
  const setFilesStatus = (message, state = "ready") => {
    if (!filesStatus) return;
    filesStatus.textContent = message; filesStatus.hidden = !message; filesStatus.dataset.state = state;
    filesStatus.setAttribute("role", state === "failed" ? "alert" : "status");
  };
  const fileError = (message) => { setFilesStatus(message, "failed"); showStatus(message, true); };
  const dialogError = (dialog, message) => {
    const feedback = dialog?.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = false; feedback.textContent = message; feedback.dataset.state = "failed"; }
  };
  const mountsEl = section.querySelector("#files-mounts");
  const browser = section.querySelector("#files-browser") || section.querySelector(".files-browser");
  const dropOverlay = section.querySelector("#files-drop-overlay");
  const breadcrumb = section.querySelector("#files-breadcrumb") || section.querySelector(".files-breadcrumb");
  const upBtn = section.querySelector("#files-up");
  const searchEl = section.querySelector("#files-search");
  const transfersEl = section.querySelector("#files-transfers");
  const listEl = section.querySelector("#files-list") || section.querySelector(".files-list");
  const emptyEl = section.querySelector(".files-empty");
  const noMatchEl = section.querySelector("#files-no-match");
  const mkdirBtn = section.querySelector("#files-mkdir");
  const mkdirDialog = section.querySelector("#files-mkdir-dialog");
  const mkdirForm = section.querySelector("#files-mkdir-form");
  const mkdirName = section.querySelector("#files-mkdir-name");
  const newName = section.querySelector("#files-new-name");
  const newTextBtn = section.querySelector("#files-new-text");
  const newDialog = section.querySelector("#files-new-dialog");
  const newForm = section.querySelector("#files-new-form");
  const renameDialog = section.querySelector("#files-rename-dialog");
  const renameForm = section.querySelector("#files-rename-form");
  const renameTargetInput = section.querySelector("#files-rename-target");
  const uploadBtn = section.querySelector("#files-upload");
  const uploadInput = section.querySelector("[data-files-input]");
  const editor = section.querySelector("#files-editor") || section.querySelector(".files-editor");
  const editorName = section.querySelector("#files-editor-name");
  const dirtyMark = section.querySelector("#files-dirty") || section.querySelector(".files-dirty");
  const expandBtn = section.querySelector("#files-editor-expand");
  const editorDownloadBtn = section.querySelector("#files-editor-download");
  const closeBtn = section.querySelector("#files-editor-close");
  const textPane = section.querySelector("#files-text-pane");
  const editorInput = editor ? editor.querySelector("textarea") : null;
  const editorMeta = section.querySelector("#files-editor-meta");
  const saveBtn = section.querySelector("#files-save");
  const binaryCard = section.querySelector("#files-binary-card");
  const binaryBadge = section.querySelector("#files-binary-badge");
  const binaryMeta = section.querySelector("#files-binary-meta");
  const binaryDownloadBtn = section.querySelector("#files-binary-download");
  const binaryReplaceBtn = section.querySelector("#files-binary-replace");
  const binaryReplaceInput = section.querySelector("[data-files-replace-input]");
  const binaryRenameBtn = section.querySelector("#files-binary-rename");
  const binaryDeleteBtn = section.querySelector("#files-binary-delete");
  if (editorInput) mountCodeEditor(editorInput);

  let app = null;
  let currentPath = ".";
  let currentEntries = [];
  let selectedPath = "";
  let selectedName = "";
  let selectedDir = false;
  // The editor owns the path it opened, so switching files never writes one
  // file's draft into another path.
  let editorPath = "";
  let editorLabel = "";
  let editorMode = "none";
  let editorExpanded = false;
  let fileReadSequence = 0;
  let fileListSequence = 0;
  let boundOwner = "";
  let bindingVersion = 0;
  let listingSnapshot = null;
  let selectedOwner = "";
  let selectedBinding = 0;
  let activeTransfers = [];
  let transferSeq = 0;
  let dragDepth = 0;
  const namedTargets = new WeakMap();
  const ownerKey = (value) => value ? `${value.agent_id}/${value.id}` : "";
  const bindingCurrent = (owner = boundOwner, version = bindingVersion) => !!owner
    && owner === boundOwner && owner === ownerKey(app) && version === bindingVersion
    && (isFleetMode() || app.agent_id === selectedAgentID)
    && Boolean(detailApp && app.id === detailApp.id && app.agent_id === detailApp.agent_id)
    && app.id === selectedAppID && view === "detail" && detailSection === "files";
  const filesWritable = (owner = boundOwner, version = bindingVersion) => bindingCurrent(owner, version)
    && (!isFleetMode() || isAppNodeReady(app));
  const selectionCurrent = () => bindingCurrent(selectedOwner, selectedBinding);
  const snapshotCurrent = (snapshot) => snapshot && snapshot === listingSnapshot && bindingCurrent(snapshot.owner, snapshot.binding);

  const setDirty = (next) => {
    filesDirty = Boolean(next);
    if (dirtyMark) dirtyMark.hidden = !filesDirty;
    if (editor) editor.dataset.dirty = String(filesDirty);
  };

  const setExpanded = (next) => {
    editorExpanded = Boolean(next);
    section.classList.toggle("app-files--expanded", editorExpanded);
    if (expandBtn) expandBtn.setAttribute("aria-pressed", String(editorExpanded));
  };

  const paintSelection = () => {
    if (!listEl) return;
    listEl.querySelectorAll("li").forEach((item) => {
      item.setAttribute("aria-selected", item.dataset.path === selectedPath ? "true" : "false");
    });
  };

  syncSelectionActions = () => {
    const canEdit = bindingCurrent();
    const canWrite = filesWritable();
    const offlineTip = app && isFleetMode() && !isAppNodeReady(app) ? "目标节点离线或未就绪，写操作已禁用" : "";
    if (editorDownloadBtn) editorDownloadBtn.disabled = busy || !canEdit || !editorPath;
    [mkdirBtn, newTextBtn, uploadBtn, saveBtn, binaryReplaceBtn, binaryRenameBtn, binaryDeleteBtn].forEach((btn) => {
      if (!btn) return;
      btn.disabled = busy || !canWrite;
      btn.title = offlineTip;
    });
    if (listEl) {
      listEl.querySelectorAll('[data-file-action="rename"], [data-file-action="delete"]').forEach((btn) => {
        btn.disabled = busy || !canWrite;
        if (offlineTip) btn.title = offlineTip;
      });
    }
  };

  const hideEditor = () => {
    const focusInside = Boolean(editor && editor.contains(document.activeElement));
    fileDraft?.touch();
    filesEditorOpen = false;
    editorMode = "none";
    editorPath = "";
    editorLabel = "";
    setDirty(false);
    setExpanded(false);
    if (editor) editor.hidden = true;
    if (textPane) textPane.hidden = false;
    if (binaryCard) binaryCard.hidden = true;
    if (editorInput) editorInput.value = "";
    if (browser) browser.hidden = false;
    if (editorName) editorName.textContent = "";
    syncSelectionActions();
    if (focusInside) browser?.focus?.();
  };

  fileDraft = makeDraft(() => (editorMode === "text" ? (editorInput?.value || "") : ""), (value) => {
    if (editorInput) editorInput.value = value || "";
    hideEditor();
  });

  const confirmLeaveDraft = async () => {
    if (editorMode === "text" && !(await confirmDiscardDrafts(["file"]))) return false;
    if (filesEditorOpen) hideEditor();
    return true;
  };

  const confirmLeave = async () => {
    if (activeTransfers.some((item) => item.state === "running")) {
      const ok = await askConfirm({
        title: "文件传输正在进行",
        body: "仍有文件正在上传或下载。离开会中止未完成的传输并清理临时文件。",
        confirm: "中止并离开",
        cancel: "继续等待",
        danger: true,
      });
      if (!ok) return false;
      abortAllTransfers();
    }
    return confirmLeaveDraft();
  };

  const selectEntry = (path, name, isDir, owner = boundOwner, binding = bindingVersion) => {
    if (path && (busy || !bindingCurrent(owner, binding))) return;
    selectedPath = path;
    selectedName = name;
    selectedDir = isDir;
    selectedOwner = path ? owner : "";
    selectedBinding = binding;
    paintSelection();
    syncSelectionActions();
  };

  const setEditorLang = (name) => {
    const wrap = editorInput && editorInput.closest(".code-editor");
    if (!wrap) return;
    wrap.dataset.lang = editorLangFor(name);
  };

  const showEditor = (path, name, content, meta = {}) => {
    filesEditorOpen = true;
    editorMode = "text";
    fileDraft.capture(content);
    setDirty(false);
    editorPath = path;
    editorLabel = name;
    selectEntry(path, name, false);
    if (browser) browser.hidden = false;
    if (editor) editor.hidden = false;
    if (textPane) textPane.hidden = false;
    if (binaryCard) binaryCard.hidden = true;
    if (editorName) editorName.textContent = path;
    if (editorDownloadBtn) editorDownloadBtn.hidden = false;
    if (expandBtn) expandBtn.hidden = false;
    if (editorMeta) {
      const bits = [];
      if (meta.size != null) bits.push(formatFileSize(meta.size));
      if (meta.mod_time) bits.push(`更新于 ${formatFileTime(meta.mod_time)}`);
      bits.push("Ctrl / ⌘ + S 保存");
      editorMeta.textContent = bits.filter(Boolean).join(" · ");
    }
    if (editorInput) {
      editorInput.hidden = false;
      editorInput.value = content;
      setEditorLang(name);
      paintCodeEditor(editorInput);
      editorInput.focus();
    }
    if (saveBtn) saveBtn.hidden = false;
    if (editor && window.matchMedia("(max-width: 1024px)").matches && typeof editor.scrollIntoView === "function") {
      editor.scrollIntoView({ block: "nearest" });
    }
  };

  const showBinaryCard = (path, name, payload) => {
    filesEditorOpen = true;
    editorMode = "binary";
    fileDraft.capture("");
    setDirty(false);
    setExpanded(false);
    editorPath = path;
    editorLabel = name;
    selectEntry(path, name, false);
    if (browser) browser.hidden = false;
    if (editor) editor.hidden = false;
    if (textPane) textPane.hidden = true;
    if (binaryCard) binaryCard.hidden = false;
    if (editorName) editorName.textContent = path;
    if (editorDownloadBtn) editorDownloadBtn.hidden = true;
    if (expandBtn) expandBtn.hidden = true;
    if (binaryBadge) {
      binaryBadge.textContent = payload.too_large ? "大文件（> 1MiB）" : "二进制文件";
      binaryBadge.className = payload.too_large
        ? "ui-badge ui-badge--warning ui-badge--plain"
        : "ui-badge ui-badge--info ui-badge--plain";
    }
    if (binaryMeta) {
      binaryMeta.replaceChildren();
      const addMeta = (label, value, key = "") => {
        if (!value) return;
        const dt = document.createElement("dt");
        dt.textContent = label;
        const dd = document.createElement("dd");
        if (key) dd.dataset.binaryMeta = key;
        dd.textContent = value;
        binaryMeta.append(dt, dd);
      };
      addMeta("路径", path, "path");
      addMeta("大小", payload.size != null ? formatFileSize(payload.size) : "未知", "size");
      if (payload.mod_time) addMeta("修改时间", formatFileTime(payload.mod_time), "mod_time");
    }
    if (editor && window.matchMedia("(max-width: 1024px)").matches && typeof editor.scrollIntoView === "function") {
      editor.scrollIntoView({ block: "nearest" });
    }
  };

  const renderMounts = () => {
    if (!mountsEl) return;
    const mounts = Array.isArray(app?.mounts) ? app.mounts : [];
    if (!mounts.length) {
      mountsEl.hidden = true;
      mountsEl.replaceChildren();
      return;
    }
    mountsEl.replaceChildren();
    const label = document.createElement("span");
    label.className = "files-mounts__label";
    label.append(iconNode("layers"), document.createTextNode("Compose 挂载"));
    mountsEl.append(label);
    const external = document.createElement("details");
    external.className = "files-mounts__external";
    const summary = document.createElement("summary");
    summary.textContent = "其他挂载";
    external.append(summary);
    mounts.forEach((mount) => {
      const kind = String(mount.kind || "").trim();
      const source = String(mount.source || "").trim();
      const target = String(mount.target || "").trim();
      const service = String(mount.service || "").trim();
      if (kind === "relative") {
        const wsPath = relativeWorkspacePath(mount.workspace_path || source.replace(/^\.\//, "")) || ".";
        const button = document.createElement("button");
        button.type = "button";
        button.className = "files-mount-chip files-mount-chip--relative";
        button.dataset.mountPath = wsPath;
        const active = wsPath !== "." && (currentPath === wsPath || currentPath.startsWith(`${wsPath}/`));
        if (active) button.setAttribute("aria-current", "true");
        button.title = `${service ? `服务 ${service} · ` : ""}${source}${target ? ` → ${target}` : ""}（点击直达工作区路径）`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        button.append(iconNode("folder"), pathSpan);
        button.addEventListener("click", () => {
          if (!busy && bindingCurrent()) jumpToMountPath(wsPath);
        });
        mountsEl.append(button);
      } else if (kind === "named") {
        const badge = document.createElement("span");
        badge.className = "files-mount-chip files-mount-chip--named";
        badge.title = `${service ? `服务 ${service} · ` : ""}Docker 命名卷 ${source}${target ? ` → ${target}` : ""}：不支持单文件浏览，会随应用整卷备份`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        const tag = document.createElement("span");
        tag.className = "files-mount-chip__tag";
        tag.textContent = "命名卷";
        badge.append(iconNode("database"), pathSpan, tag);
        external.append(badge);
      } else if (kind === "host") {
        const badge = document.createElement("span");
        badge.className = "files-mount-chip files-mount-chip--host";
        badge.title = `${service ? `服务 ${service} · ` : ""}宿主机挂载 ${source}${target ? ` → ${target}` : ""}：位于工作区边界外，不在工作区浏览与备份范围内`;
        const pathSpan = document.createElement("span");
        pathSpan.className = "files-mount-chip__path";
        pathSpan.textContent = target ? `${source} → ${target}` : source;
        const tag = document.createElement("span");
        tag.className = "files-mount-chip__tag";
        tag.textContent = "宿主机路径";
        badge.append(iconNode("lock"), pathSpan, tag);
        external.append(badge);
      }
    });
    if (external.childElementCount > 1) mountsEl.append(external);
    mountsEl.hidden = mountsEl.childElementCount <= 1;
  };

  const renderBreadcrumb = () => {
    if (upBtn) upBtn.hidden = currentPath === ".";
    if (!breadcrumb) return;
    breadcrumb.replaceChildren();
    const snapshot = listingSnapshot;
    const addCrumb = (label, path, current) => {
      if (current) {
        const currentNode = document.createElement("span");
        currentNode.textContent = label;
        currentNode.setAttribute("aria-current", "page");
        breadcrumb.append(currentNode);
        return;
      }
      const button = document.createElement("button");
      button.type = "button";
      button.className = "ui-btn ui-btn--ghost ui-btn--sm";
      button.textContent = label;
      button.addEventListener("click", () => { if (snapshotCurrent(snapshot)) requestList(path); });
      breadcrumb.append(button);
    };
    const parts = currentPath === "." ? [] : currentPath.split("/").filter(Boolean);
    addCrumb("工作区", ".", parts.length === 0);
    let acc = "";
    parts.forEach((part, index) => {
      const sep = document.createElement("span");
      sep.className = "files-sep";
      sep.textContent = "/";
      sep.setAttribute("aria-hidden", "true");
      breadcrumb.append(sep);
      acc = acc ? `${acc}/${part}` : part;
      addCrumb(part, acc, index === parts.length - 1);
    });
    renderMounts();
  };

  const openFile = async (path, name) => {
    if (!bindingCurrent()) return false;
    const owner = boundOwner;
    const binding = bindingVersion;
    if (filesEditorOpen && editorPath === path) return true;
    if (editorMode === "text" && !(await confirmLeaveDraft())) return false;
    if (!bindingCurrent(owner, binding)) return false;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") {
      fileError(workspacePathError);
      return false;
    }
    const target = app;
    const navigation = navigationSnapshot();
    const revision = fileDraft.revision;
    const request = ++fileReadSequence;
    const current = () => bindingCurrent(owner, binding) && navigationCurrent(navigation) && app?.id === target.id
      && revision === fileDraft.revision && request === fileReadSequence;
    setFilesStatus(`正在读取文件 ${relative}…`, "loading");
    try {
      const payload = await postAppFiles(target, { action: "read", path: relative });
      if (!current()) return false;
      const label = name || relative.split("/").pop();
      if (payload.binary || payload.too_large) {
        showBinaryCard(relative, label, payload);
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      const content = typeof payload.content === "string" ? payload.content : "";
      if (new TextEncoder().encode(content).length > MAX_WORKSPACE_FILE_BYTES) {
        showBinaryCard(relative, label, { ...payload, too_large: true });
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      if (!looksLikeText(content)) {
        showBinaryCard(relative, label, { ...payload, binary: true });
        setFilesStatus(`已打开 ${relative}`);
        return true;
      }
      showEditor(relative, label, content, payload);
      setFilesStatus(`已打开 ${relative}`);
      showStatus("已打开工作区文件。", false);
      return true;
    } catch (error) {
      if (!current()) return false;
      fileError(`读取文件失败：${error.message}`);
      return false;
    }
  };

  const openEntry = async (path, name, owner, binding) => {
    if (busy || !bindingCurrent(owner, binding)) return;
    if (filesEditorOpen && editorPath === path) {
      selectEntry(path, name, false, owner, binding);
      return;
    }
    const previous = { path: selectedPath, name: selectedName, dir: selectedDir, owner: selectedOwner, binding: selectedBinding };
    selectEntry(path, name, false, owner, binding);
    if (await openFile(path, name)) return;
    if (filesEditorOpen && editorPath) selectEntry(editorPath, editorLabel, false, owner, binding);
    else selectEntry(previous.path, previous.name, previous.dir, previous.owner, previous.binding);
  };

  const openNewFile = async (path, name, target) => {
    if (!target || !bindingCurrent(target.owner, target.binding)) return false;
    if (!(await confirmLeaveDraft())) return false;
    if (!bindingCurrent(target.owner, target.binding)) return false;
    showEditor(path, name, "");
    return true;
  };

  const triggerDownload = async (path, name) => {
    if (!bindingCurrent()) return;
    const target = app;
    const owner = boundOwner;
    const binding = bindingVersion;
    const filename = name || path.split("/").pop();
    const controller = new AbortController();
    const item = {
      id: ++transferSeq,
      kind: "download",
      name: filename,
      path,
      state: "running",
      percent: 0,
      label: "下载 · 0 B",
      cancelled: false,
      controller,
    };
    activeTransfers.push(item);
    renderTransfers();
    setFilesStatus(`正在下载 ${filename}…`, "loading");
    try {
      await downloadWorkspaceFile(target, path, filename, (received, total) => {
        if (!bindingCurrent(owner, binding) || item.cancelled) return;
        const pct = total > 0 ? Math.min(99, Math.round((received / total) * 100)) : 50;
        item.percent = pct;
        item.label = total > 0
          ? `下载 · ${formatFileSize(received)} / ${formatFileSize(total)} · ${pct}%`
          : `下载 · ${formatFileSize(received)}`;
        renderTransfers();
        const pctText = total > 0 ? ` (${pct}%)` : "";
        setFilesStatus(`正在下载 ${filename} · ${formatFileSize(received)}${pctText}`, "loading");
      }, { signal: controller.signal });
      if (!bindingCurrent(owner, binding) || item.cancelled) return;
      item.state = "done";
      item.percent = 100;
      item.label = "下载完成";
      renderTransfers();
      setFilesStatus(`已下载 ${filename}`, "ready");
      showStatus(`已开始下载 ${filename}。`, false);
    } catch (error) {
      if (item.cancelled || error?.name === "AbortError") {
        item.state = "cancelled";
        item.label = "已取消下载";
        renderTransfers();
        if (bindingCurrent(owner, binding)) {
          setFilesStatus(`已取消下载 ${filename}`, "ready");
          showStatus(`已取消下载 ${filename}。`, false, "cancelled");
        }
      } else {
        item.state = "failed";
        item.label = error?.message || "下载失败";
        renderTransfers();
        if (bindingCurrent(owner, binding)) fileError(`下载失败：${error.message}`);
      }
    } finally {
      item.controller = null;
      const doneID = item.id;
      setTimeout(() => {
        activeTransfers = activeTransfers.filter((entry) => entry.id !== doneID || entry.state === "running" || entry.state === "failed");
        renderTransfers();
      }, 3500);
    }
  };

  const openRenameDialog = (path) => {
    if (busy || !filesWritable() || !renameDialog || typeof renameDialog.showModal !== "function") return;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") return;
    namedTargets.set(renameDialog, { app, owner: boundOwner, binding: bindingVersion, path: relative });
    if (renameTargetInput) renameTargetInput.value = relative;
    const feedback = renameDialog.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = true; feedback.textContent = ""; }
    const copy = renameDialog.querySelector(".files-dialog-copy");
    if (copy) copy.textContent = `当前路径：${relative}。输入工作区内的目标相对路径即可重命名或移动。`;
    openDialog(renameDialog, renameTargetInput);
    if (renameTargetInput) {
      const slash = relative.lastIndexOf("/");
      renameTargetInput.setSelectionRange(slash + 1, relative.length);
    }
  };

  const renderEntries = () => {
    if (!listEl) return;
    const snapshot = listingSnapshot;
    const query = (searchEl?.value || "").trim().toLocaleLowerCase();
    const sorted = [...currentEntries].sort((left, right) => {
      if (Boolean(left.dir) !== Boolean(right.dir)) return left.dir ? -1 : 1;
      return String(left.name || left.path).localeCompare(String(right.name || right.path), undefined, { sensitivity: "base" });
    });
    const visible = query
      ? sorted.filter((entry) => String(entry.name || entry.path || "").toLocaleLowerCase().includes(query))
      : sorted;
    listEl.replaceChildren();
    let listed = 0;
    visible.forEach((entry) => {
      const entryPath = relativeWorkspacePath(entry.path || entry.name);
      if (!entryPath) return;
      listed += 1;
      const item = document.createElement("li");
      item.dataset.path = entryPath;
      item.dataset.kind = entry.dir ? "dir" : "file";
      item.setAttribute("aria-selected", selectedPath === entryPath ? "true" : "false");

      const nameWrap = document.createElement("div");
      nameWrap.className = "files-list-name";
      const kind = document.createElement("span");
      kind.className = "files-kind";
      kind.dataset.kind = entry.dir ? "dir" : "file";
      kind.append(iconNode(entry.dir ? "folder" : "file"));
      const open = document.createElement("button");
      open.type = "button";
      open.className = "files-name";
      open.title = entryPath;
      open.textContent = entry.dir ? `${entry.name || entryPath}/` : (entry.name || entryPath);
      open.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot)) return;
        if (entry.dir) requestList(entryPath);
        else openEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
      });
      nameWrap.append(kind, open);
      item.append(nameWrap);

      const meta = document.createElement("div");
      meta.className = "files-meta";
      if (!entry.dir && entry.size != null) {
        const size = document.createElement("span");
        size.className = "files-size";
        size.textContent = formatFileSize(entry.size);
        meta.append(size);
      }
      if (entry.mod_time) {
        const mtime = document.createElement("span");
        mtime.className = "files-mtime";
        mtime.textContent = formatFileTime(entry.mod_time);
        meta.append(mtime);
      }
      if (meta.childNodes.length) item.append(meta);

      const actions = document.createElement("div");
      actions.className = "files-row-actions";
      const rowWritable = filesWritable();
      const offlineTip = app && isFleetMode() && !isAppNodeReady(app) ? "目标节点离线或未就绪，写操作已禁用" : "";
      const renameBtn = document.createElement("button");
      renameBtn.type = "button";
      renameBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      renameBtn.dataset.fileAction = "rename";
      renameBtn.title = offlineTip || "重命名 / 移动";
      renameBtn.disabled = busy || !rowWritable;
      renameBtn.setAttribute("aria-label", `重命名 ${entry.name || entryPath}`);
      renameBtn.append(iconNode("edit"));
      renameBtn.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot) || !filesWritable() || busy) return;
        openRenameDialog(entryPath);
      });
      actions.append(renameBtn);

      if (!entry.dir) {
        const dlBtn = document.createElement("button");
        dlBtn.type = "button";
        dlBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
        dlBtn.dataset.fileAction = "download";
        dlBtn.title = "下载";
        dlBtn.setAttribute("aria-label", `下载 ${entry.name || entryPath}`);
        dlBtn.append(iconNode("download"));
        dlBtn.addEventListener("click", (event) => {
          event.stopPropagation();
          if (!snapshotCurrent(snapshot) || busy) return;
          triggerDownload(entryPath, entry.name || entryPath);
        });
        actions.append(dlBtn);
      }

      const delBtn = document.createElement("button");
      delBtn.type = "button";
      delBtn.className = "ui-btn ui-btn--ghost ui-btn--icon ui-btn--sm";
      delBtn.dataset.fileAction = "delete";
      delBtn.title = offlineTip || "删除";
      delBtn.disabled = busy || !rowWritable;
      delBtn.setAttribute("aria-label", `删除 ${entry.name || entryPath}`);
      delBtn.append(iconNode("trash"));
      delBtn.addEventListener("click", (event) => {
        event.stopPropagation();
        if (!snapshotCurrent(snapshot) || busy) return;
        selectEntry(entryPath, entry.name || entryPath, Boolean(entry.dir), snapshot.owner, snapshot.binding);
        removePath(entryPath, entry.name || entryPath);
      });
      actions.append(delBtn);

      item.append(actions);
      item.addEventListener("click", (event) => {
        if (event.target.closest(".files-row-actions")) return;
        if (!snapshotCurrent(snapshot)) return;
        if (entry.dir) requestList(entryPath);
        else openEntry(entryPath, entry.name || entryPath, snapshot.owner, snapshot.binding);
      });
      listEl.append(item);
    });
    if (emptyEl) emptyEl.hidden = currentEntries.length !== 0;
    if (noMatchEl) noMatchEl.hidden = currentEntries.length === 0 || listed !== 0;
  };

  const loadList = async (path, options = {}) => {
    if (!bindingCurrent()) return false;
    const relative = relativeWorkspacePath(path);
    if (!relative) {
      fileError(workspacePathError);
      return false;
    }
    const target = app;
    const owner = boundOwner;
    const binding = bindingVersion;
    const context = contextSnapshot();
    const request = ++fileListSequence;
    setFilesStatus(`正在读取目录 ${relative}…`, "loading");
    const current = () => bindingCurrent(owner, binding) && contextCurrent(context) && selectedAppID === target.id
      && view === "detail" && request === fileListSequence;
    try {
      const payload = await postAppFiles(target, { action: "list", path: relative });
      if (!current()) return false;
      currentPath = relativeWorkspacePath(payload.path) || relative;
      listingSnapshot = { owner, binding, path: currentPath };
      currentEntries = Array.isArray(payload.entries) ? payload.entries : [];
      if (searchEl && options.clearSearch !== false && currentPath !== path) searchEl.value = "";
      if (!filesEditorOpen) {
        const visible = currentEntries.some((entry) => relativeWorkspacePath(entry.path || entry.name) === selectedPath);
        if (!visible) selectEntry("", "", false);
      }
      renderBreadcrumb();
      if (listEl) listEl.dataset.stale = "false";
      renderEntries();
      const total = currentEntries.length;
      setFilesStatus(total ? `目录已读取 · ${total} 项` : "此目录为空", total ? "ready" : "empty");
      return true;
    } catch (error) {
      if (!current()) return false;
      if (options.fallbackFileIfNotDir && /不是目录/.test(error.message || "")) {
        const parent = parentWorkspacePath(relative);
        await loadList(parent);
        if (bindingCurrent(owner, binding)) {
          await openEntry(relative, relative.split("/").pop(), owner, binding);
        }
        return true;
      }
      const retained = snapshotCurrent(listingSnapshot);
      if (listEl) {
        if (!retained) { currentEntries = []; listEl.replaceChildren(); }
        listEl.dataset.stale = String(!!retained);
      }
      if (emptyEl) emptyEl.hidden = true;
      if (noMatchEl) noMatchEl.hidden = true;
      fileError(`目录 ${relative} 读取失败。${retained ? `显示该应用上次读取的 ${currentPath}。` : "未获得该应用的目录快照。"}${error.message}`);
      return false;
    }
  };

  const jumpToMountPath = async (mountPath) => {
    const owner = boundOwner;
    const binding = bindingVersion;
    if (!bindingCurrent(owner, binding)) return;
    if (!(await confirmLeaveDraft())) return;
    if (!bindingCurrent(owner, binding)) return;
    fileReadSequence += 1;
    if (searchEl) searchEl.value = "";
    loadList(mountPath, { fallbackFileIfNotDir: true });
  };

  const requestList = async (path) => {
    const owner = boundOwner;
    const binding = bindingVersion;
    if (!bindingCurrent(owner, binding)) return;
    if (!(await confirmLeaveDraft())) return;
    if (!bindingCurrent(owner, binding)) return;
    fileReadSequence += 1;
    if (searchEl) searchEl.value = "";
    loadList(path);
  };

  const removePath = async (path, name) => {
    if (isScopeBusy("files") || !filesWritable()) return;
    const relative = relativeWorkspacePath(path);
    if (!relative || relative === ".") { fileError(relative === "." ? "不能删除应用工作区根目录" : workspacePathError); return; }
    const target = app;
    setScopeBusy("files", section, true);
    try {
      if (!(await askConfirm({
        title: "删除工作区文件",
        body: `节点 ${agentDisplayName(effectiveAgentFor(target)) || target.agent_id || ""} · 应用 ${target.id}\n确认删除 ${name || relative}？路径：${relative}。取消不会更改工作区。`,
        confirm: "删除", cancel: "取消", danger: true,
      }))) { showStatus("已取消，工作区未更改。", false); return; }
      await postAppFiles(target, { action: "delete", path: relative });
      if (selectedPath === relative || editorPath === relative || editorPath.startsWith(`${relative}/`)) hideEditor();
      showStatus("已删除工作区文件。", false);
      if (await loadList(currentPath, { clearSearch: false }) === false) showStatus("文件已删除，但目录刷新失败。", true, "partial");
    } catch (error) { fileError(error.message); }
    finally { setScopeBusy("files", section, false); }
  };

  const renderTransfers = () => {
    if (!transfersEl) return;
    if (!activeTransfers.length) {
      transfersEl.hidden = true;
      transfersEl.replaceChildren();
      return;
    }
    transfersEl.hidden = false;
    transfersEl.replaceChildren();
    activeTransfers.forEach((item) => {
      const row = document.createElement("div");
      row.className = "files-transfer";
      row.dataset.state = item.state;
      const top = document.createElement("div");
      top.className = "files-transfer__top";
      const nameNode = document.createElement("span");
      nameNode.className = "files-transfer__name";
      nameNode.textContent = item.name;
      nameNode.title = item.path;
      const stat = document.createElement("span");
      stat.className = "files-transfer__stat";
      stat.textContent = item.label;
      top.append(nameNode, stat);
      if (item.state === "running") {
        const cancelBtn = document.createElement("button");
        cancelBtn.type = "button";
        cancelBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
        cancelBtn.textContent = "取消";
        cancelBtn.addEventListener("click", () => {
          item.cancelled = true;
          item.controller?.abort();
        });
        top.append(cancelBtn);
      }
      const bar = document.createElement("div");
      bar.className = "files-transfer__bar";
      const fill = document.createElement("div");
      fill.className = "files-transfer__fill";
      fill.style.width = `${Math.max(0, Math.min(100, item.percent || 0))}%`;
      bar.append(fill);
      row.append(top, bar);
      transfersEl.append(row);
    });
  };

  const abortAllTransfers = () => {
    activeTransfers.forEach((item) => {
      if (item.state === "running") {
        item.cancelled = true;
        item.controller?.abort();
      }
    });
  };

  const uploadSingleFile = async (targetApp, file, targetPath, item) => {
    if (file.size > MAX_WORKSPACE_BINARY_BYTES) {
      item.state = "failed";
      item.label = "文件超过 32MiB 上限";
      item.percent = 0;
      renderTransfers();
      return false;
    }
    const controller = new AbortController();
    item.controller = controller;
    let uploadID = "";
    try {
      const initPayload = await postAppFiles(targetApp, {
        action: "upload-init",
        path: targetPath,
        size: file.size,
      }, { signal: controller.signal });
      uploadID = String(initPayload.upload_id || "").trim();
      if (!uploadID) throw new Error("服务端未返回上传会话标识");
      const chunkSize = Math.min(
        WORKSPACE_TRANSFER_CHUNK_BYTES,
        Math.max(64 * 1024, Number(initPayload.chunk_size) || WORKSPACE_TRANSFER_CHUNK_BYTES),
      );
      const buffer = await file.arrayBuffer();
      const bytes = new Uint8Array(buffer);
      const checksum = await sha256Hex(buffer);
      for (let offset = 0; offset < bytes.length; offset += chunkSize) {
        if (item.cancelled) throw Object.assign(new Error("已取消"), { cancelled: true });
        const end = Math.min(offset + chunkSize, bytes.length);
        const chunkData = bytesToBase64(bytes.subarray(offset, end));
        for (let attempt = 0; attempt <= 2; attempt += 1) {
          try {
            await postAppFiles(targetApp, {
              action: "upload-chunk",
              path: targetPath,
              upload_id: uploadID,
              offset,
              data: chunkData,
            }, { signal: controller.signal });
            break;
          } catch (chunkErr) {
            if (item.cancelled || !isTransientTransferError(chunkErr) || attempt >= 2) throw chunkErr;
            await sleepWithAbort(600 * (attempt + 1), controller.signal);
          }
        }
        const pct = bytes.length > 0 ? Math.round((end / bytes.length) * 95) : 95;
        item.percent = pct;
        item.label = `${formatFileSize(end)} / ${formatFileSize(bytes.length)} · ${pct}%`;
        renderTransfers();
      }
      if (item.cancelled) throw Object.assign(new Error("已取消"), { cancelled: true });
      item.label = "正在校验并落盘…";
      item.percent = 98;
      renderTransfers();
      await postAppFiles(targetApp, {
        action: "upload-commit",
        path: targetPath,
        upload_id: uploadID,
        size: file.size,
        ...(checksum ? { sha256: checksum } : {}),
      }, { signal: controller.signal });
      uploadID = "";
      item.state = "done";
      item.percent = 100;
      item.label = `已完成 · ${formatFileSize(file.size)}`;
      renderTransfers();
      return true;
    } catch (error) {
      if (uploadID) {
        postAppFiles(targetApp, { action: "upload-abort", path: targetPath, upload_id: uploadID }).catch(() => {});
      }
      if (item.cancelled || error?.name === "AbortError" || error?.cancelled) {
        item.state = "cancelled";
        item.label = "已取消";
      } else {
        item.state = "failed";
        item.label = error?.message || "上传失败";
      }
      renderTransfers();
      return false;
    } finally {
      item.controller = null;
    }
  };

  const uploadFilesQueue = async (files, options = {}) => {
    const list = Array.from(files || []).filter(Boolean);
    if (!list.length || !bindingCurrent()) return;
    const owner = boundOwner;
    const binding = bindingVersion;
    const targetApp = app;
    const baseDir = currentPath;
    const items = [];
    for (const file of list) {
      const targetPath = options.overridePath || joinWorkspacePath(baseDir, file.name);
      if (!targetPath) {
        fileError(`${file.name}：${workspacePathError}`);
        continue;
      }
      const item = {
        id: ++transferSeq,
        name: file.name,
        path: targetPath,
        state: "running",
        percent: 0,
        label: `0 B / ${formatFileSize(file.size)}`,
        cancelled: false,
        controller: null,
      };
      items.push({ file, item });
      activeTransfers.push(item);
    }
    if (!items.length) return;
    renderTransfers();
    let succeeded = 0;
    let failed = 0;
    for (const { file, item } of items) {
      if (!bindingCurrent(owner, binding)) {
        item.state = "cancelled";
        item.label = "已中止";
        continue;
      }
      const ok = await uploadSingleFile(targetApp, file, item.path, item);
      if (ok) succeeded += 1;
      else if (item.state === "failed") failed += 1;
    }
    if (!bindingCurrent(owner, binding)) return;
    if (succeeded > 0) {
      showStatus(failed ? `已上传 ${succeeded} 个文件，${failed} 个失败。` : `已上传 ${succeeded} 个工作区文件。`, failed > 0, failed > 0 ? "partial" : "succeeded");
      await loadList(baseDir, { clearSearch: false });
      if (options.overridePath && editorPath === options.overridePath) {
        const refreshedPath = editorPath;
        const refreshedName = editorLabel;
        editorPath = "";
        await openFile(refreshedPath, refreshedName);
      }
    } else if (failed > 0) {
      showStatus(`上传失败（${failed} 个文件）。`, true);
    } else {
      showStatus("已取消上传。", false, "cancelled");
    }
    const batchIDs = new Set(items.map(({ item }) => item.id));
    setTimeout(() => {
      activeTransfers = activeTransfers.filter((entry) => !batchIDs.has(entry.id) || entry.state === "running" || entry.state === "failed");
      renderTransfers();
    }, 3500);
  };

  const openNamedDialog = (dialog, input) => {
    if (!filesWritable() || !dialog || typeof dialog.showModal !== "function") return;
    fileReadSequence += 1;
    fileListSequence += 1;
    namedTargets.set(dialog, { app, owner: boundOwner, binding: bindingVersion, path: currentPath });
    if (input) input.value = "";
    const feedback = dialog.querySelector("[data-dialog-feedback]");
    if (feedback) { feedback.hidden = true; feedback.textContent = ""; }
    const copy = dialog.querySelector(".files-dialog-copy");
    if (copy) copy.textContent = `应用 ${app.id} · 当前目录 ${currentPath}。使用工作区内的相对名称。`;
    openDialog(dialog, input);
  };
  const closeNamedDialog = (dialog) => {
    if (dialog && dialog.open) dialog.close();
  };
  section.querySelectorAll("[data-dialog-close]").forEach((button) => {
    button.addEventListener("click", () => {
      const dialog = button.closest("dialog");
      closeNamedDialog(dialog);
    });
  });

  if (searchEl) {
    searchEl.addEventListener("input", () => renderEntries());
  }

  if (browser) {
    const setDrag = (active) => {
      browser.dataset.dragOver = active ? "true" : "false";
      if (dropOverlay) dropOverlay.hidden = !active;
    };
    browser.addEventListener("dragenter", (event) => {
      if (!event.dataTransfer?.types?.includes("Files") || !filesWritable()) return;
      event.preventDefault();
      dragDepth += 1;
      setDrag(true);
    });
    browser.addEventListener("dragover", (event) => {
      if (!event.dataTransfer?.types?.includes("Files") || !filesWritable()) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "copy";
    });
    browser.addEventListener("dragleave", (event) => {
      if (!event.dataTransfer?.types?.includes("Files")) return;
      dragDepth = Math.max(0, dragDepth - 1);
      if (dragDepth === 0) setDrag(false);
    });
    browser.addEventListener("drop", (event) => {
      event.preventDefault();
      dragDepth = 0;
      setDrag(false);
      if (busy || !filesWritable()) return;
      const dropped = event.dataTransfer?.files;
      if (dropped && dropped.length) uploadFilesQueue(dropped);
    });
  }

  if (mkdirBtn) {
    mkdirBtn.addEventListener("click", () => {
      if (busy || !app) return;
      openNamedDialog(mkdirDialog, mkdirName);
    });
  }
  if (mkdirForm) {
    mkdirForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(mkdirDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const name = mkdirName ? mkdirName.value.trim() : "";
      if (!name) {
        if (mkdirName) mkdirName.focus();
        return;
      }
      const next = joinWorkspacePath(target.path, name);
      if (!next) {
        dialogError(mkdirDialog, workspacePathError);
        return;
      }
      setScopeBusy("files", section, true);
      try {
        await postAppFiles(target.app, { action: "mkdir", path: next });
        if (mkdirName) mkdirName.value = "";
        closeNamedDialog(mkdirDialog);
        showStatus("已新建目录。", false);
        if (await loadList(target.path, { clearSearch: false }) === false) showStatus(`目录 ${next} 已创建，但目录刷新失败。无需重复创建。`, true, "partial");
      } catch (error) {
        dialogError(mkdirDialog, error.message);
      } finally {
        setScopeBusy("files", section, false);
      }
    });
  }
  if (newTextBtn) {
    newTextBtn.addEventListener("click", async () => {
      if (busy || !app) return;
      if (!(await confirmLeaveDraft())) return;
      openNamedDialog(newDialog, newName);
    });
  }
  if (newForm) {
    newForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(newDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const name = newName ? newName.value.trim() : "";
      if (!name) {
        showStatus("请填写要新建的文本文件名。", true);
        if (newName) newName.focus();
        return;
      }
      const next = joinWorkspacePath(target.path, name);
      if (!next) {
        dialogError(newDialog, workspacePathError);
        return;
      }
      if (newName) newName.value = "";
      closeNamedDialog(newDialog);
      if (!(await openNewFile(next, name, target))) return;
      fileDraft.capture(null);
      setDirty(true);
    });
  }
  if (renameForm) {
    renameForm.addEventListener("submit", async (event) => {
      event.preventDefault();
      if (busy || !app) return;
      const target = namedTargets.get(renameDialog);
      if (!target || !bindingCurrent(target.owner, target.binding)) return;
      const nextPath = relativeWorkspacePath(renameTargetInput ? renameTargetInput.value : "");
      if (!nextPath || nextPath === ".") {
        dialogError(renameDialog, workspacePathError);
        return;
      }
      if (nextPath === target.path) {
        closeNamedDialog(renameDialog);
        return;
      }
      setScopeBusy("files", section, true);
      try {
        await postAppFiles(target.app, { action: "rename", path: target.path, target: nextPath });
        closeNamedDialog(renameDialog);
        if (editorPath === target.path) {
          editorPath = nextPath;
          editorLabel = nextPath.split("/").pop();
          if (editorName) editorName.textContent = nextPath;
          if (editorMode === "text") {
            setEditorLang(editorLabel);
            paintCodeEditor(editorInput);
          } else if (editorMode === "binary" && binaryMeta) {
            const pathField = binaryMeta.querySelector('[data-binary-meta="path"]');
            if (pathField) pathField.textContent = nextPath;
          }
          selectEntry(nextPath, editorLabel, false, target.owner, target.binding);
        } else if (editorPath && editorPath.startsWith(`${target.path}/`)) {
          hideEditor();
        }
        showStatus(`已重命名为 ${nextPath}。`, false);
        if (await loadList(currentPath, { clearSearch: false }) === false) {
          showStatus("已完成重命名，但目录刷新失败。", true, "partial");
        }
      } catch (error) {
        dialogError(renameDialog, error.message);
      } finally {
        setScopeBusy("files", section, false);
      }
    });
  }
  if (uploadBtn && uploadInput) {
    uploadBtn.addEventListener("click", () => {
      if (busy || !filesWritable()) return;
      uploadInput.click();
    });
    uploadInput.addEventListener("change", () => {
      const files = uploadInput.files ? Array.from(uploadInput.files) : [];
      uploadInput.value = "";
      if (!files.length || busy || !filesWritable()) return;
      uploadFilesQueue(files);
    });
  }
  if (binaryDownloadBtn) {
    binaryDownloadBtn.addEventListener("click", () => {
      if (busy || !bindingCurrent() || !editorPath) return;
      triggerDownload(editorPath, editorLabel);
    });
  }
  if (binaryReplaceBtn && binaryReplaceInput) {
    binaryReplaceBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      binaryReplaceInput.click();
    });
    binaryReplaceInput.addEventListener("change", () => {
      const file = binaryReplaceInput.files && binaryReplaceInput.files[0];
      binaryReplaceInput.value = "";
      if (!file || busy || !filesWritable() || !editorPath) return;
      uploadFilesQueue([file], { overridePath: editorPath });
    });
  }
  if (binaryRenameBtn) {
    binaryRenameBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      openRenameDialog(editorPath);
    });
  }
  if (binaryDeleteBtn) {
    binaryDeleteBtn.addEventListener("click", () => {
      if (busy || !filesWritable() || !editorPath) return;
      removePath(editorPath, editorLabel);
    });
  }
  if (expandBtn) {
    expandBtn.addEventListener("click", () => {
      if (!filesEditorOpen || editorMode !== "text") return;
      setExpanded(!editorExpanded);
    });
  }
  if (editorDownloadBtn) {
    editorDownloadBtn.addEventListener("click", () => {
      if (busy || !bindingCurrent() || !editorPath) return;
      if (editorMode === "text" && filesDirty && editorInput) {
        downloadTextFile(editorLabel || editorPath.split("/").pop(), editorInput.value);
        showStatus("已下载当前编辑内容。", false);
        return;
      }
      triggerDownload(editorPath, editorLabel);
    });
  }
  if (saveBtn) {
    saveBtn.addEventListener("click", async () => {
      if (busy || !filesWritable() || !filesEditorOpen || editorMode !== "text" || !editorPath) return;
      const target = app;
      const path = editorPath;
      const content = editorInput ? editorInput.value : "";
      if (new TextEncoder().encode(content).length > MAX_WORKSPACE_FILE_BYTES) {
        fileError("文件超过 1MiB 上限");
        return;
      }
      setScopeBusy("files", section, true);
      try {
        await postAppFiles(target, { action: "write", path, content });
        fileDraft.capture(content);
        setDirty(false);
        showStatus("已保存工作区文件。", false);
        if (await loadList(currentPath, { clearSearch: false }) === false) showStatus("文件已保存，但目录刷新失败。请稍后刷新，无需重复保存。", true, "partial");
      } catch (error) {
        showStatus(error.message, true);
      } finally {
        setScopeBusy("files", section, false);
      }
    });
  }
  if (upBtn) {
    upBtn.addEventListener("click", () => {
      if (busy || currentPath === ".") return;
      requestList(parentWorkspacePath(currentPath));
    });
  }
  if (closeBtn) {
    closeBtn.addEventListener("click", async () => {
      if (!(await confirmLeaveDraft())) return;
      if (browser) browser.hidden = false;
      loadList(currentPath, { clearSearch: false });
    });
  }
  section.querySelector("#files-refresh")?.addEventListener("click", () => { if (!busy) requestList(currentPath); });
  syncSelectionActions();
  if (editorInput) {
    editorInput.addEventListener("input", () => {
      fileDraft.touch();
      setDirty(fileDraft.dirty);
      paintCodeEditor(editorInput);
    });
  }

  const unbind = () => {
    abortAllTransfers();
    activeTransfers = [];
    renderTransfers();
    bindingVersion += 1;
    fileReadSequence += 1;
    fileListSequence += 1;
    app = null;
    boundOwner = "";
    filesMountedFor = "";
    listingSnapshot = null;
    currentPath = ".";
    currentEntries = [];
    selectedPath = "";
    selectedName = "";
    selectedDir = false;
    selectedOwner = "";
    dragDepth = 0;
    if (browser) browser.dataset.dragOver = "false";
    if (dropOverlay) dropOverlay.hidden = true;
    if (searchEl) searchEl.value = "";
    hideEditor();
    fileDraft.capture("");
    if (listEl) { listEl.replaceChildren(); delete listEl.dataset.stale; }
    if (breadcrumb) breadcrumb.replaceChildren();
    if (mountsEl) { mountsEl.replaceChildren(); mountsEl.hidden = true; }
    if (emptyEl) emptyEl.hidden = true;
    if (noMatchEl) noMatchEl.hidden = true;
    setFilesStatus("");
    closeNamedDialog(mkdirDialog);
    closeNamedDialog(newDialog);
    closeNamedDialog(renameDialog);
    namedTargets.delete(mkdirDialog);
    namedTargets.delete(newDialog);
    namedTargets.delete(renameDialog);
  };
  return {
    bind(nextApp) {
      const owner = ownerKey(nextApp);
      if (!owner || owner !== boundOwner) {
        unbind();
        app = nextApp;
        boundOwner = owner;
        filesMountedFor = owner;
        syncSelectionActions();
        if (owner) { renderBreadcrumb(); loadList("."); }
      } else {
        app = nextApp;
        renderMounts();
        syncSelectionActions();
        if (!listingSnapshot && !filesEditorOpen) loadList(currentPath);
      }
    },
    unbind,
    confirmLeave,
    discard: hideEditor,
  };
};

const filesWorkspace = mountAppFiles();
