/* 文件共享页面：登录、目录浏览和文件操作。
   主题（跟随系统浅色/深色）与对话框/按钮/输入框外观由 ui-kit 提供；
   本文件只负责业务请求、列表渲染和操作反馈。 */

const i18n = window.NREUI && window.NREUI.i18n;
const isEn = () => Boolean(i18n && typeof i18n.isEn === "function" && i18n.isEn());
const pick = (zh, en) => (isEn() ? en : zh);
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["文件共享", "File Share"],
    brand_name: ["文件共享", "File Share"],
    login_title: ["打开你的个人目录", "Open your personal folder"],
    login_lede: [
      "用户名可自定，不必注册；每个名字隔离一份目录，口令是部署时的共享口令。",
      "Pick any username—no registration needed. Each name gets an isolated folder; use the deployment share password."
    ],
    username: ["用户名", "Username"],
    username_placeholder: ["自己起一个名字", "Choose any name"],
    password: ["共享口令", "Share Password"],
    login_submit: ["进入目录", "Open Folder"],
    manager_title: ["浏览与上传文件", "Browse & Upload Files"],
    manager_lede: [
      "当前目录的路径、文件和操作都在下面；上传与新建目录作用于当前目录，挂载说明收在页尾。",
      "Current folder path, files, and actions are shown below. Uploads and new folders apply to the current directory; WebDAV mount info is at the bottom."
    ],
    current_user: ["当前用户", "Current User"],
    logout: ["退出", "Sign Out"],
    workspace_aria: ["文件目录", "File directory"],
    crumbs_aria: ["当前路径", "Current path"],
    upload: ["上传", "Upload"],
    mkdir: ["新建目录", "New Folder"],
    retry: ["重试", "Retry"],
    listing_aria: ["目录内容", "Directory contents"],
    table_caption: ["当前目录的文件和子目录", "Files and folders in the current directory"],
    col_name: ["名称", "Name"],
    col_type: ["类型", "Type"],
    col_size: ["大小", "Size"],
    col_actions: ["操作", "Actions"],
    empty_title: ["这个目录还是空的", "This folder is empty"],
    empty_desc: ["先上传一个文件，或在这里新建子目录，再继续整理。", "Upload a file or create a subfolder here to get started."],
    empty_upload: ["上传文件", "Upload File"],
    mount_label: ["挂载地址", "Mount URL"],
    mount_desc_1: [
      "用任意 WebDAV 客户端挂载上面的地址即可读写同一份目录。HTTP Basic 的用户名会选择独立目录，口令为共享口令；同一口令作 Bearer 时进入共享根。",
      "Mount the URL above with any WebDAV client to read and write the same folder. HTTP Basic username selects an isolated folder with the share password; using the same password as Bearer opens the shared root."
    ],
    mount_desc_2: [
      "系统文件管理器或 rclone 里选择 WebDAV，填入地址、用户名与共享口令即可；修改文件后重新进入目录查看最新内容。",
      "In your OS file manager or rclone, choose WebDAV and enter the URL, username, and share password; reopen the folder after changes to refresh."
    ],
    mkdir_desc: ["在当前目录下创建一个子目录。", "Create a subfolder inside the current directory."],
    mkdir_name: ["目录名称", "Folder Name"],
    cancel: ["取消", "Cancel"],
    confirm: ["确定", "Confirm"],
    rename: ["重命名", "Rename"],
    rename_desc: ["只改当前目录下的这一项名称，内容不变。", "Only renames this item in the current directory; contents stay unchanged."],
    rename_name: ["新名称", "New Name"],
    save: ["保存", "Save"]
  });
}

const credentialUsernameKey = "webdav.username";
const credentialPasswordKey = "webdav.password";

const origin = window.location.origin.replace(/\/$/, "");
const davUrl = origin + "/dav/";
const davNode = document.querySelector("#dav-url");
if (davNode) {
  davNode.textContent = davUrl;
}

const loginView = document.querySelector("#login-view");
const managerView = document.querySelector("#manager-view");
const loginForm = document.querySelector("#login-form");
const loginUsername = document.querySelector("#login-username");
const loginPassword = document.querySelector("#login-password");
const loginError = document.querySelector("#login-error");
const logoutButton = document.querySelector("#logout-button");
const currentUsername = document.querySelector("#current-username");
const whoInitial = document.querySelector("#who-initial");
const listing = document.querySelector("#listing");
const empty = document.querySelector("#empty");
const tableWrap = document.querySelector("#table-wrap");
const emptyUpload = document.querySelector("#empty-upload");
const emptyMkdir = document.querySelector("#empty-mkdir");
const crumbs = document.querySelector("#crumbs");
const statusNode = document.querySelector("#status");
const uploadButton = document.querySelector("#upload-button");
const uploadInput = document.querySelector("#upload-input");
const mkdirButton = document.querySelector("#mkdir-button");
const mkdirDialog = document.querySelector("#mkdir-dialog");
const mkdirForm = document.querySelector("#mkdir-form");
const mkdirName = document.querySelector("#mkdir-name");
const mkdirCancel = document.querySelector("#mkdir-cancel");
const mkdirSubmit = document.querySelector("#mkdir-submit");
const mkdirError = document.querySelector("#mkdir-error");
const renameDialog = document.querySelector("#rename-dialog");
const renameForm = document.querySelector("#rename-form");
const renameName = document.querySelector("#rename-name");
const renameCancel = document.querySelector("#rename-cancel");
const renameSubmit = document.querySelector("#rename-submit");
const renameError = document.querySelector("#rename-error");
const statusRow = document.querySelector(".file-status-row");
const statusRetry = document.querySelector("#status-retry");
const listingRegion = document.querySelector("#listing-region");
const listingLoading = document.querySelector("#listing-loading");

let currentPath = "/";
let lastEntries = [];
let renameTarget = null;
let listBusy = false;

const encodeBasic = (username, password) => {
  const bytes = new TextEncoder().encode(username + ":" + password);
  let binary = "";
  bytes.forEach((byte) => {
    binary += String.fromCharCode(byte);
  });
  return "Basic " + btoa(binary);
};

const readCredentials = () => {
  const username = sessionStorage.getItem(credentialUsernameKey) || "";
  const password = sessionStorage.getItem(credentialPasswordKey) || "";
  if (!username || !password) {
    return null;
  }
  return { username, password };
};

const saveCredentials = (username, password) => {
  sessionStorage.setItem(credentialUsernameKey, username);
  sessionStorage.setItem(credentialPasswordKey, password);
};

const clearCredentials = () => {
  sessionStorage.removeItem(credentialUsernameKey);
  sessionStorage.removeItem(credentialPasswordKey);
};

const withAuthHeaders = (headers) => {
  const next = headers ? Object.assign({}, headers) : {};
  const credentials = readCredentials();
  if (credentials) {
    next.Authorization = encodeBasic(credentials.username, credentials.password);
  }
  return next;
};

const showLogin = () => {
  if (loginView) {
    loginView.hidden = false;
  }
  if (managerView) {
    managerView.hidden = true;
  }
};

const showManager = (username) => {
  if (loginView) {
    loginView.hidden = true;
  }
  if (managerView) {
    managerView.hidden = false;
  }
  if (currentUsername) {
    currentUsername.textContent = username || "";
  }
  if (whoInitial) {
    const trimmed = (username || "").trim();
    whoInitial.textContent = trimmed ? trimmed.slice(0, 1) : "";
  }
};

const setLoginError = (message) => {
  if (!loginError) {
    return;
  }
  loginError.hidden = !message;
  loginError.textContent = message || "";
};

const showStatus = (message, tone) => {
  if (!statusNode) {
    return;
  }
  statusNode.hidden = !message;
  statusNode.textContent = message || "";
  if (message && tone) {
    statusNode.dataset.tone = tone;
  } else {
    delete statusNode.dataset.tone;
  }
  if (statusRow) {
    statusRow.hidden = !message;
  }
  if (statusRetry) {
    statusRetry.hidden = !(message && tone === "error");
  }
};

const setBusy = (node, busy) => {
  if (!node) {
    return;
  }
  if (window.NREUI && typeof window.NREUI.setBusy === "function") {
    window.NREUI.setBusy(node, busy);
    return;
  }
  if (busy) {
    node.setAttribute("aria-busy", "true");
    node.disabled = true;
  } else {
    node.removeAttribute("aria-busy");
    node.disabled = false;
  }
};

const openDialog = (dialog) => {
  if (!dialog) {
    return;
  }
  if (window.NREUI && typeof window.NREUI.openDialog === "function") {
    window.NREUI.openDialog(dialog);
    return;
  }
  if (dialog.showModal) {
    dialog.showModal();
  }
};

const closeDialog = (dialog) => {
  if (!dialog) {
    return;
  }
  if (window.NREUI && typeof window.NREUI.closeDialog === "function") {
    window.NREUI.closeDialog(dialog);
    return;
  }
  if (dialog.open && dialog.close) {
    dialog.close();
  }
};

const resetManagerState = () => {
  currentPath = "/";
  renameTarget = null;
  closeDialog(mkdirDialog);
  closeDialog(renameDialog);
  if (listing) {
    listing.replaceChildren();
  }
  if (tableWrap) {
    tableWrap.hidden = true;
  }
  if (empty) {
    empty.hidden = true;
  }
  if (listingLoading) {
    listingLoading.hidden = true;
  }
  if (listingRegion) {
    listingRegion.removeAttribute("aria-busy");
  }
  [uploadButton, mkdirButton].forEach((button) => {
    if (button) {
      button.disabled = false;
    }
  });
  listBusy = false;
  showStatus("", "");
};

const setListBusy = (busy) => {
  listBusy = busy;
  if (listingRegion) {
    if (busy) {
      listingRegion.setAttribute("aria-busy", "true");
    } else {
      listingRegion.removeAttribute("aria-busy");
    }
  }
  if (listingLoading) {
    listingLoading.hidden = !busy;
  }
  if (busy) {
    if (tableWrap) {
      tableWrap.hidden = true;
    }
    if (empty) {
      empty.hidden = true;
    }
  }
  if (crumbs) {
    crumbs.querySelectorAll("button").forEach((button) => {
      button.disabled = busy;
    });
  }
  if (listing) {
    listing.querySelectorAll(".file-name-button").forEach((button) => {
      button.disabled = busy;
    });
  }
  [uploadButton, mkdirButton].forEach((button) => {
    if (button) {
      button.disabled = busy;
    }
  });
};

class ApiFailure extends Error {
  constructor(code, details) {
    super(code || "api_failure");
    this.name = "ApiFailure";
    this.code = code || "";
    this.status = details && details.status ? details.status : 0;
    this.kind = (details && details.kind) || "api";
    this.cause = details && details.cause;
  }
}

const apiErrorMessages = {
  unauthorized: "共享口令不正确，请重新输入。",
  "path is not found": "找不到这个路径，可能已被移动或删除。",
  "path is not a directory": "这个路径不是目录，请返回上一级重试。",
  "directory cannot be listed": "目录暂时无法列出，请稍后重试。",
  "path is a directory": "这是一个目录，不能作为文件下载。",
  "upload is invalid": "上传内容无效，请选择文件后重试。",
  "upload name is invalid": "文件名称无效，请改名后重试。",
  "path is invalid": "路径无效，请检查名称后重试。",
  "directory cannot be created": "目录创建失败，可能已存在同名项。",
  "rename is invalid": "重命名参数无效，请检查名称后重试。",
  "rename failed": "重命名没有完成，请稍后重试。",
  "delete failed": "删除没有完成，请稍后重试。",
  "file cannot be written": "文件写入失败，请检查磁盘空间后重试。",
  "path is outside the share root": "路径超出共享目录范围，请返回共享根后重试。",
  "request is invalid": "请求无效，请刷新页面后重试。",
};

const apiErrorMessagesEn = {
  unauthorized: "Incorrect share password. Please try again.",
  "path is not found": "Path not found. It may have been moved or deleted.",
  "path is not a directory": "This path is not a folder. Go back and try again.",
  "directory cannot be listed": "Unable to list directory right now. Please try again.",
  "path is a directory": "This is a folder and cannot be downloaded as a file.",
  "upload is invalid": "Invalid upload payload. Select a file and try again.",
  "upload name is invalid": "Invalid file name. Rename it and try again.",
  "path is invalid": "Invalid path. Check the name and try again.",
  "directory cannot be created": "Failed to create folder. An item with the same name may already exist.",
  "rename is invalid": "Invalid rename request. Check the name and try again.",
  "rename failed": "Rename did not complete. Please try again.",
  "delete failed": "Delete did not complete. Please try again.",
  "file cannot be written": "Failed to write file. Check disk space and try again.",
  "path is outside the share root": "Path is outside the shared root. Return to root and try again.",
  "request is invalid": "Invalid request. Refresh the page and try again.",
};

const failureMessage = (error) => {
  if (!error) {
    return pick("操作没有完成，请稍后重试。", "Action did not complete. Please try again.");
  }
  if (error.kind === "network") {
    if (isEn()) return "Network unavailable. Check your connection and try again.";
    return "网络不可用，请检查连接后重试。";
  }
  if (error.status === 401) {
    return isEn() ? apiErrorMessagesEn.unauthorized : apiErrorMessages.unauthorized;
  }
  if (error.status === 403) {
    return pick("没有权限执行这个操作，请重新输入共享口令。", "Permission denied. Please re-enter the share password.");
  }
  if (isEn()) {
    return apiErrorMessagesEn[error.code] || "Action did not complete. Please try again.";
  }
  return apiErrorMessages[error.code] || "操作没有完成，请稍后重试。";
};

const logFailure = (error) => {
  console.error("[webdav] 原始错误", error && error.cause ? error.cause : error);
};

const apiFetch = async (path, options) => {
  try {
    return await fetch(path, options);
  } catch (cause) {
    throw new ApiFailure("network", { kind: "network", cause });
  }
};

const apiFailure = async (response) => {
  const payload = await response.json().catch(() => ({}));
  const code = payload && typeof payload.error === "string" ? payload.error : "";
  console.error("[webdav] API 返回错误", response.status, code);
  return new ApiFailure(code, { status: response.status, code });
};

const requestJSON = async (path, options) => {
  const response = await apiFetch(path, options);
  if (response.status === 204) {
    return {};
  }
  if (!response.ok) {
    throw await apiFailure(response);
  }
  return response.json().catch(() => ({}));
};

const handleFailure = (error, prefix) => {
  logFailure(error);
  const message = failureMessage(error);
  if (error && error.status === 401) {
    clearCredentials();
    resetManagerState();
    setLoginError(message);
    if (loginPassword) {
      loginPassword.value = "";
    }
    showLogin();
    return { message, unauthorized: true };
  }
  showStatus((prefix ? prefix + "：" : "") + message, "error");
  return { message, unauthorized: false };
};

const confirmAction = (options) => {
  if (window.NREUI && typeof window.NREUI.confirm === "function") {
    return window.NREUI.confirm(options);
  }
  return Promise.resolve(window.confirm(options.message || "确认执行？"));
};

const joinPath = (dir, name) => {
  if (!dir || dir === "/") {
    return "/" + name;
  }
  return dir.replace(/\/$/, "") + "/" + name;
};


const pathLabel = (dir) => (dir && dir !== "/" ? dir : pick("共享根", "Shared Root"));

const sendJSON = async (path, body) => {
  const response = await apiFetch(path, {
    method: "POST",
    headers: withAuthHeaders({ "Content-Type": "application/json" }),
    body: JSON.stringify(body),
  });
  if (response.status === 204) {
    return {};
  }
  if (!response.ok) {
    throw await apiFailure(response);
  }
  return response.json().catch(() => ({}));
};

const loadList = async (dir) => {
  const target = dir || "/";
  const previousPath = currentPath;
  const previousTableHidden = tableWrap ? tableWrap.hidden : true;
  const previousEmptyHidden = empty ? empty.hidden : true;
  currentPath = target;
  renderCrumbs(target);
  setListBusy(true);
  if (isEn()) {
    showStatus("Loading " + pathLabel(target) + "...", "");
  } else {
    showStatus("正在加载 " + pathLabel(target) + "…", "");
  }
  try {
    const payload = await requestJSON("/api/list?path=" + encodeURIComponent(target), {
      headers: withAuthHeaders(),
    });
    const entries = payload.entries || [];
    lastEntries = entries;
    currentPath = payload.path || target;
    renderCrumbs(currentPath);
    renderListing(entries);
    if (tableWrap) {
      tableWrap.hidden = entries.length === 0;
    }
    if (empty) {
      empty.hidden = entries.length > 0;
    }
    showStatus("", "");
  } catch (error) {
    currentPath = previousPath;
    renderCrumbs(previousPath);
    if (tableWrap) {
      tableWrap.hidden = previousTableHidden;
    }
    if (empty) {
      empty.hidden = previousEmptyHidden;
    }
    throw error;
  } finally {
    setListBusy(false);
  }
};

const downloadFile = async (name) => {
  const response = await apiFetch("/api/download?path=" + encodeURIComponent(joinPath(currentPath, name)), {
    headers: withAuthHeaders(),
  });
  if (!response.ok) {
    throw await apiFailure(response);
  }
  const blob = await response.blob();
  const objectURL = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = objectURL;
  link.download = name;
  link.rel = "noopener";
  document.body.append(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(objectURL);
};

const renderCrumbs = (dir) => {
  if (!crumbs) {
    return;
  }
  crumbs.replaceChildren();
  const parts = (dir || "/").split("/").filter(Boolean);
  const add = (label, target, isCurrent) => {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = label;
    if (isCurrent) {
      button.setAttribute("aria-current", "page");
    }
    button.addEventListener("click", () => {
      if (isCurrent || listBusy) {
        return;
      }
      showStatus("", "");
      loadList(target).catch((error) => handleFailure(error));
    });
    crumbs.append(button);
  };
  add(pick("共享根", "Shared Root"), "/", parts.length === 0);
  let prefix = "";
  parts.forEach((part, index) => {
    prefix += "/" + part;
    const sep = document.createElement("span");
    sep.className = "crumb-sep";
    sep.setAttribute("aria-hidden", "true");
    crumbs.append(sep);
    add(part, prefix, index === parts.length - 1);
  });
};

const openRename = (entry) => {
  renameTarget = entry;
  if (renameName) {
    renameName.value = entry.name;
  }
  setRenameError("");
  openDialog(renameDialog);
  if (renameName) {
    renameName.focus();
    if (typeof renameName.select === "function") {
      renameName.select();
    }
  }
};

const setRenameError = (message) => {
  if (!renameError) {
    return;
  }
  renameError.hidden = !message;
  renameError.textContent = message || "";
};

const deleteConfirmation = (entry) => {
  if (entry.dir) {
    const zh = {
      title: "删除目录",
      message: "“" + entry.name + "” 及其中的全部内容一并删除且不可恢复？",
      confirmLabel: "删除目录",
      tone: "danger",
    };
    return isEn()
      ? {
          title: "Delete folder",
          message: 'Delete "' + entry.name + '" and all of its contents permanently?',
          confirmLabel: "Delete folder",
          tone: "danger",
        }
      : zh;
  }
  const zh = {
    title: "删除文件",
    message: "“" + entry.name + "”？删除后不可恢复。",
    confirmLabel: "删除文件",
    tone: "danger",
  };
  return isEn()
    ? {
        title: "Delete file",
        message: 'Delete "' + entry.name + '" permanently?',
        confirmLabel: "Delete file",
        tone: "danger",
      }
    : zh;
};

const renderListing = (entries) => {
  if (!listing) {
    return;
  }
  listing.replaceChildren();
  entries.forEach((entry) => {
    const row = document.createElement("tr");
    row.className = entry.dir ? "row-dir" : "row-file";
    const nameCell = document.createElement("td");
    const typeCell = document.createElement("td");
    const sizeCell = document.createElement("td");
    const actionCell = document.createElement("td");
    actionCell.className = "row-actions ui-table__actions";
    const typePill = document.createElement("span");
    typePill.className = "ui-badge ui-badge--plain";
    typePill.textContent = entry.dir ? pick("目录", "Folder") : pick("文件", "File");
    typeCell.append(typePill);
    if (entry.dir) {
      sizeCell.textContent = "—";
    } else {
      const sizeText = typeof entry.size_text === "string" && entry.size_text ? entry.size_text : "—";
      const sizeExact = typeof entry.size_exact === "string" ? entry.size_exact : "";
      sizeCell.textContent = sizeText;
      if (sizeExact) {
        sizeCell.title = sizeExact + " bytes";
        sizeCell.setAttribute("aria-label", isEn() ? sizeText + ", exact size " + sizeExact + " bytes" : sizeText + "，精确大小 " + sizeExact + " 字节");
      }
    }
    const open = document.createElement("button");
    open.type = "button";
    open.className = "file-name-button";
    const glyph = document.createElement("span");
    glyph.className = "file-glyph";
    glyph.setAttribute("aria-hidden", "true");
    const label = document.createElement("span");
    label.className = "file-name";
    label.textContent = entry.name;
    open.append(glyph, label);
    if (entry.dir) {
      open.addEventListener("click", () => {
        if (listBusy) {
          return;
        }
        showStatus("", "");
        loadList(joinPath(currentPath, entry.name)).catch((error) => handleFailure(error));
      });
    } else {
      open.addEventListener("click", () => {
        if (listBusy) {
          return;
        }
        showStatus("", "");
        downloadFile(entry.name).catch((error) => handleFailure(error));
      });
    }
    nameCell.append(open);
    const rename = document.createElement("button");
    rename.type = "button";
    rename.className = "ui-btn ui-btn--ghost ui-btn--sm";
    rename.textContent = pick("重命名", "Rename");
    rename.addEventListener("click", () => openRename(entry));
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "ui-btn ui-btn--danger-soft ui-btn--sm";
    remove.textContent = pick("删除", "Delete");
    remove.addEventListener("click", async () => {
      const confirmed = await confirmAction(deleteConfirmation(entry));
      if (!confirmed) {
        showStatus(pick("已取消删除，内容未变。", "Delete cancelled. Nothing changed."), "");
        return;
      }
      const kindLabel = entry.dir ? pick("目录", "folder") : pick("文件", "file");
      let deleted = false;
      setBusy(remove, true);
      showStatus(isEn() ? "Deleting " + kindLabel + " " + entry.name + "..." : "正在删除" + kindLabel + " " + entry.name + "…", "");
      try {
        await sendJSON("/api/delete", { path: joinPath(currentPath, entry.name) });
        deleted = true;
        await loadList(currentPath);
        showStatus(isEn() ? "Deleted " + kindLabel + " " + entry.name + "." : "已删除" + kindLabel + " " + entry.name + "。", "success");
      } catch (error) {
        handleFailure(error, deleted ? pick("刷新目录失败", "Refresh failed") : pick("删除失败", "Delete failed"));
      } finally {
        setBusy(remove, false);
      }
    });
    actionCell.append(rename, remove);
    row.append(nameCell, typeCell, sizeCell, actionCell);
    listing.append(row);
  });
};

const uploadFile = async (file) => {
  if (!file || listBusy) {
    return;
  }
  setBusy(uploadButton, true);
  showStatus(isEn() ? "Uploading " + file.name + "..." : "正在上传 " + file.name + "…", "");
  let uploaded = false;
  try {
    const body = new FormData();
    body.set("path", currentPath);
    body.set("file", file, file.name);
    const response = await apiFetch("/api/upload", { method: "POST", headers: withAuthHeaders(), body });
    if (!response.ok) {
      throw await apiFailure(response);
    }
    uploaded = true;
    await loadList(currentPath);
    showStatus(isEn() ? "Uploaded " + file.name + "." : "已上传 " + file.name + "。", "success");
  } catch (error) {
    handleFailure(error, uploaded ? pick("刷新目录失败", "Refresh failed") : pick("上传失败", "Upload failed"));
  } finally {
    setBusy(uploadButton, false);
  }
};

if (uploadButton && uploadInput) {
  uploadButton.addEventListener("click", () => uploadInput.click());
  uploadInput.addEventListener("change", () => {
    const file = uploadInput.files && uploadInput.files[0];
    uploadInput.value = "";
    uploadFile(file);
  });
}

if (emptyUpload && uploadInput) {
  emptyUpload.addEventListener("click", () => uploadInput.click());
}

const setMkdirError = (message) => {
  if (!mkdirError) {
    return;
  }
  mkdirError.hidden = !message;
  mkdirError.textContent = message || "";
};

const openMkdir = () => {
  setMkdirError("");
  if (mkdirName) {
    mkdirName.value = "";
  }
  openDialog(mkdirDialog);
  if (mkdirName) {
    mkdirName.focus();
  }
};

if (mkdirButton) {
  mkdirButton.addEventListener("click", openMkdir);
}

if (emptyMkdir) {
  emptyMkdir.addEventListener("click", openMkdir);
}

if (mkdirDialog && mkdirForm && mkdirName) {
  mkdirForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (mkdirSubmit && mkdirSubmit.disabled) {
      return;
    }
    const name = mkdirName.value.trim();
    if (!name) {
      setMkdirError(pick("请填写目录名称。", "Please enter a folder name."));
      mkdirName.focus();
      return;
    }
    setBusy(mkdirSubmit, true);
    let created = false;
    try {
      await sendJSON("/api/mkdir", { path: joinPath(currentPath, name) });
      created = true;
      closeDialog(mkdirDialog);
      await loadList(currentPath);
      showStatus(pick("已新建目录。", "Folder created."), "success");
    } catch (error) {
      const failure = handleFailure(error, created ? pick("刷新目录失败", "Refresh failed") : pick("新建目录失败", "Failed to create folder"));
      if (!failure.unauthorized && !created) {
        setMkdirError(failure.message);
      }
    } finally {
      setBusy(mkdirSubmit, false);
    }
  });
  if (mkdirCancel) {
    mkdirCancel.addEventListener("click", () => closeDialog(mkdirDialog));
  }
  mkdirDialog.addEventListener("close", () => {
    mkdirName.value = "";
    setMkdirError("");
  });
}

if (renameDialog && renameForm && renameName) {
  renameForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (renameSubmit && renameSubmit.disabled) {
      return;
    }
    const next = renameName.value.trim();
    if (!next) {
      setRenameError(pick("请填写新名称。", "Please enter a new name."));
      renameName.focus();
      return;
    }
    if (!renameTarget || next === renameTarget.name) {
      closeDialog(renameDialog);
      return;
    }
    setBusy(renameSubmit, true);
    let renamed = false;
    try {
      await sendJSON("/api/rename", {
        from: joinPath(currentPath, renameTarget.name),
        to: joinPath(currentPath, next),
      });
      renamed = true;
      closeDialog(renameDialog);
      await loadList(currentPath);
      showStatus(pick("已重命名。", "Renamed."), "success");
    } catch (error) {
      const failure = handleFailure(error, renamed ? pick("刷新目录失败", "Refresh failed") : pick("重命名失败", "Rename failed"));
      if (!failure.unauthorized && !renamed) {
        setRenameError(failure.message);
      }
    } finally {
      setBusy(renameSubmit, false);
    }
  });
  if (renameCancel) {
    renameCancel.addEventListener("click", () => closeDialog(renameDialog));
  }
  renameDialog.addEventListener("close", () => {
    renameTarget = null;
    renameName.value = "";
    setRenameError("");
  });
}

if (loginForm && loginUsername && loginPassword) {
  loginForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    const username = loginUsername.value.trim();
    const password = loginPassword.value;
    if (!username || !password) {
      setLoginError(pick("请填写用户名和共享口令。", "Please enter username and share password."));
      return;
    }
    try {
      setLoginError("");
      const payload = await requestJSON("/api/list?path=/", {
        headers: { Authorization: encodeBasic(username, password) },
      });
      saveCredentials(username, password);
      loginPassword.value = "";
      showManager(username);
      showStatus("", "");
      const entries = payload.entries || [];
      lastEntries = entries;
      currentPath = payload.path || "/";
      renderCrumbs(currentPath);
      renderListing(entries);
      if (tableWrap) {
        tableWrap.hidden = entries.length === 0;
      }
      if (empty) {
        empty.hidden = entries.length > 0;
      }
    } catch (error) {
      logFailure(error);
      setLoginError(failureMessage(error));
    }
  });
}

if (logoutButton) {
  logoutButton.addEventListener("click", () => {
    clearCredentials();
    resetManagerState();
    setLoginError("");
    if (loginPassword) {
      loginPassword.value = "";
    }
    showLogin();
  });
}

if (statusRetry) {
  statusRetry.addEventListener("click", () => {
    if (listBusy) {
      return;
    }
    showStatus("", "");
    loadList(currentPath).catch((error) => handleFailure(error));
  });
}

const restoreSession = () => {
  const credentials = readCredentials();
  if (!credentials) {
    showLogin();
    return;
  }
  showManager(credentials.username);
  loadList("/").catch((error) => {
    handleFailure(error);
  });
};

if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    if (managerView && !managerView.hidden) {
      renderCrumbs(currentPath);
      renderListing(lastEntries);
    }
  });
}

restoreSession();