const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => Array.from(document.querySelectorAll(selector));
const i18n = window.NREUI && window.NREUI.i18n;
const isEn = () => Boolean(i18n && typeof i18n.isEn === "function" && i18n.isEn());
const pick = (zh, en) => (isEn() ? en : zh);

if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["资源加速", "Resource Accelerator"],
    hero_lede: [
      "一处入口，加速镜像、代码仓库与常用包管理。",
      "One domain to accelerate container registries, repositories, and package managers."
    ],
    tab_usage: ["用法", "Usage"],
    tab_mirrors: ["镜像", "Mirrors"],
    theme_toggle: ["切换深浅色", "Toggle light/dark theme"],
    endpoint_aria: ["加速入口", "Accelerator endpoint"],
    endpoint_label: [
      "当前域名即加速入口",
      "Current domain is your accelerator endpoint"
    ],
    supported_services: ["支持的服务", "Supported services"],
    probe_button: ["连通性测速", "Probe latency"],
    copy_endpoint: ["复制入口", "Copy endpoint"],
    paste_heading: ["粘贴链接、命令或镜像名", "Paste a link, command, or image reference"],
    paste_desc: [
      "支持 GitHub、Hugging Face、npm、PyPI、Go、Cargo 链接，完整命令或容器镜像引用。",
      "Supports GitHub, Hugging Face, npm, PyPI, Go, Cargo URLs, full commands, or container image refs."
    ],
    convert_mode_aria: ["转换模式", "Conversion mode"],
    mode_single: ["单条", "Single"],
    mode_batch: ["批量", "Batch"],
    shortcut_focus: ["聚焦", "Focus"],
    convert_input_label: ["原始链接或镜像名", "Original URL or image reference"],
    convert_placeholder: [
      "github.com/owner/repo、docker pull nginx:latest、pip install requests 或 HF 链接",
      "github.com/owner/repo, docker pull nginx:latest, pip install requests, or HF URL"
    ],
    batch_input_label: ["批量原始链接或命令（每行一条）", "Batch URLs or commands (one per line)"],
    batch_placeholder: [
      "每行粘贴一条链接、命令或镜像名，例如：\ngithub.com/cli/cli\nghcr.io/home-assistant/home-assistant:stable\nhuggingface.co/bert-base-uncased/resolve/main/config.json",
      "Paste one URL, command, or image ref per line, e.g.:\ngithub.com/cli/cli\nghcr.io/home-assistant/home-assistant:stable\nhuggingface.co/bert-base-uncased/resolve/main/config.json"
    ],
    batch_format_aria: ["批量输出格式", "Batch output format"],
    batch_fmt_auto: ["自动命令", "Auto"],
    batch_fmt_url: ["仅地址", "URLs Only"],
    batch_fmt_download: ["下载命令", "Commands"],
    batch_fill_sample: ["填入示例", "Load samples"],
    paste_clipboard: ["从剪贴板粘贴", "Paste from clipboard"],
    clear_input: ["清空输入", "Clear input"],
    clear_esc: ["清空（Esc）", "Clear (Esc)"],
    samples_aria: ["示例", "Examples"],
    try_label: ["试试", "Try"],
    sample_release: ["发行包", "Release"],
    sample_repo: ["克隆仓库", "Clone Repo"],
    sample_script: ["安装脚本", "Install Script"],
    sample_docker: ["Docker 镜像", "Docker Image"],
    recent_aria: ["最近转换", "Recent conversions"],
    convert_support: [
      "自动识别 git clone、curl、wget、docker pull、npm/pnpm/yarn、pip/uv、go get、cargo add 命令；支持 GitHub、Hugging Face、npm、PyPI、Go Proxy、Cargo 与主流公共容器仓。",
      "Auto-detects git clone, curl, wget, docker pull, npm/pnpm/yarn, pip/uv, go get, and cargo add; supports GitHub, Hugging Face, npm, PyPI, Go Proxy, Cargo, and major container registries."
    ],
    output_heading: ["加速结果", "Accelerated Output"],
    output_desc: ["实时生成当前域名前缀后的完整地址或命令。", "Generates the prefixed URL or command in real time."],
    copy: ["复制", "Copy"],
    copy_all: ["复制全部", "Copy all"],
    idle_title: [
      "自动识别 git clone、curl、wget、docker pull、npm、pip、go、cargo 与 10 大公共容器镜像仓",
      "Auto-detects git clone, curl, wget, docker pull, npm, pip, go, cargo, and 10 public container registries"
    ],
    idle_image_ref: ["镜像引用", "Image ref"],
    offline_pack: ["离线包", "Offline Pack"],
    convert_kind_default: ["GitHub 文件", "GitHub File"],
    output_format: ["输出格式", "Output format"],
    open: ["打开", "Open"],
    add_offline: ["加入离线包", "Add to pack"],
    quick_ref_title: ["常用速查", "Quick Reference"],
    quick_ref_desc: ["选择需要加速的生态，所有命令已自动填入当前域名。", "Pick an ecosystem below; every command already includes your domain."],
    docker_desc: ["拉取镜像与配置全局镜像源", "Pull images and configure a global registry mirror"],
    os_aria: ["操作系统", "Operating system"],
    docker_pull_label: ["直接拉取镜像", "Pull image directly"],
    docker_mirror_label: ["镜像源配置", "Mirror config"],
    docker_other_registries_suffix: [" 在前缀后保留原域名，如 ", " keep their original host after the prefix, e.g. "],
    period: ["。", "."],
    github_desc: ["发行包下载、脚本改写、仓库克隆与全局 Git 换源", "Releases, script rewriting, git clone, and global Git insteadOf"],
    github_file_label: ["下载发行包或文件", "Download release or file"],
    github_script_label: ["运行安装脚本", "Run install script"],
    github_clone_label: ["克隆仓库", "Clone repository"],
    git_insteadof_label: ["全局 Git 透明换源与恢复", "Global Git mirror & reset"],
    github_note: [
      "下载 .sh 与 .ps1 脚本时，内含的 GitHub、Hugging Face、npm、PyPI、Go 与 Cargo 直链会自动改写为当前域名；支持 Git LFS 对象下载。",
      "Direct GitHub, Hugging Face, npm, PyPI, Go, and Cargo URLs inside .sh and .ps1 scripts are automatically rewritten; Git LFS downloads are supported."
    ],
    hf_desc: ["模型权重、数据集与 Git LFS", "Model weights, datasets, and Git LFS"],
    shell_aria: ["命令行环境", "Shell environment"],
    hf_endpoint_label: ["hf / huggingface-cli 走加速", "Use mirror with hf / huggingface-cli"],
    hf_download_label: ["下载模型文件", "Download model file"],
    hf_clone_label: ["克隆模型仓库（Git LFS）", "Clone model repo (Git LFS)"],
    hf_note: [
      "设置 HF_ENDPOINT 指向 /huggingface.co 后，hf download、huggingface-cli、transformers 与 Git LFS 拉取均自动走当前域名。",
      "Point HF_ENDPOINT to /huggingface.co so hf download, huggingface-cli, transformers, and Git LFS all route through this domain."
    ],
    npm_desc: ["JavaScript 包管理器 registry（含 tarball 加速重写）", "JavaScript package registry with tarball acceleration"],
    pm_aria: ["包管理器", "Package manager"],
    npm_registry_label: ["设置全局 registry", "Set global registry"],
    npm_once_label: ["单次临时加速安装", "One-off accelerated install"],
    npm_reset_label: ["恢复默认官方源", "Restore official registry"],
    npm_note: [
      "自动重写包元数据中的 dist.tarball 地址并完整保留 @scope%2fpkg 作用域包路径。",
      "Rewrites dist.tarball URLs in packuments and preserves scoped @scope%2fpkg paths."
    ],
    pypi_desc: ["Python 包索引与 wheel/sdist 加速下载", "Python package index and wheel/sdist acceleration"],
    py_tool_aria: ["Python 工具", "Python tool"],
    pypi_global_label: ["设置全局镜像源", "Set global index URL"],
    pypi_once_label: ["单次临时加速安装", "One-off accelerated install"],
    pypi_reset_label: ["恢复默认官方源", "Restore official PyPI"],
    pypi_note: [
      "自动重写 /simple/ 索引内的 files.pythonhosted.org 包下载地址，元数据与包文件均走当前域名。",
      "Rewrites files.pythonhosted.org links inside /simple/ indexes so both metadata and wheels route through this domain."
    ],
    go_desc: ["Go 模块代理与校验和数据库", "Go module proxy and checksum database"],
    go_proxy_label: ["配置 GOPROXY 加速", "Configure GOPROXY mirror"],
    go_reset_label: ["恢复默认配置", "Restore default Go proxy"],
    go_note: [
      "同时代理 proxy.golang.org 与 sum.golang.org，保留 direct 回退以兼容私有模块。",
      "Proxies both proxy.golang.org and sum.golang.org while keeping direct fallback for private modules."
    ],
    cargo_desc: ["crates.io Sparse 稀疏索引与 crate 归档加速", "crates.io sparse index and crate archive mirror"],
    cargo_config_label: ["写入配置文件", "Write config file"],
    cargo_note: [
      "自动改写 sparse index 的 config.json 下载基址指向当前域名的 static.crates.io 代理；移除该配置段即可恢复官方源。",
      "Rewrites sparse index config.json download base to this domain's static.crates.io proxy; remove the section to restore official crates.io."
    ],
    mirrors_title: ["镜像工作台", "Mirror Workbench"],
    mirrors_desc: [
      "搜索镜像并点选标签，或直接填写引用，生成可用 docker load 导入的离线包。",
      "Search images and pick tags, or enter refs directly to build an offline tar archive for docker load."
    ],
    max_images_badge: ["最多 16 个镜像", "Up to 16 images"],
    search_heading: ["搜索", "Search"],
    search_desc: ["按名称查找 Docker Hub 仓库。", "Find Docker Hub repositories by name."],
    image_name: ["镜像名称", "Image name"],
    search_placeholder: ["搜索 Docker Hub，如 nginx", "Search Docker Hub, e.g. nginx"],
    no_search_title: ["还没有搜索结果", "No search results yet"],
    no_search_desc: ["输入镜像名后搜索，或点选常用官方仓库。", "Enter an image name to search, or pick a popular official repo."],
    load_more: ["加载更多", "Load more"],
    tags_heading: ["标签", "Tags"],
    tags_desc: ["点选标签加入离线包。", "Click tags to add them to the offline pack."],
    image_label: ["镜像", "Image"],
    tag_image_placeholder: ["如 alpine 或 bitnami/redis", "e.g. alpine or bitnami/redis"],
    view_tags: ["查看标签", "List tags"],
    filter_tags_label: ["筛选标签", "Filter tags"],
    filter_tags_placeholder: ["筛选已加载的标签", "Filter loaded tags"],
    filter_arch_aria: ["按架构筛选", "Filter by architecture"],
    all: ["全部", "All"],
    no_tags_title: ["还没有标签", "No tags loaded"],
    no_tags_desc: ["点击左侧仓库，或直接输入镜像名查看标签。", "Click a repository on the left or enter an image name to view tags."],
    load_more_tags: ["加载更多标签", "Load more tags"],
    offline_desc: ["生成可导入的 images.tar。", "Build a portable images.tar archive."],
    images_label: ["镜像引用，每行一个", "Image references, one per line"],
    generate_short: ["生成", "Build"],
    platform_label: ["架构", "Platform"],
    platform_default: ["默认 linux/amd64", "Default linux/amd64"],
    platform_custom: ["自定义平台…", "Custom platform..."],
    platform_custom_label: ["自定义目标平台", "Custom target platform"],
    platform_custom_placeholder: ["如 linux/arm64/v8 或 linux/s390x", "e.g. linux/arm64/v8 or linux/s390x"],
    keep_compressed: ["保留压缩层", "Keep compressed layers"],
    platform_help: [
      "所选架构不存在时自动回退至首个可用平台；关闭压缩层兼容性更好但体积更大。",
      "Falls back to the first available platform if missing; disabling compression improves compatibility at larger size."
    ],
    pack_submit: ["生成离线包", "Build offline pack"],
    clear: ["清空", "Clear"],
    cli_help_summary: ["在服务器上用命令行下载", "Download from server CLI"]
  });
}

const store = {
  get(key) {
    try {
      return window.localStorage.getItem(`accelerator-sources.${key}`);
    } catch (_error) {
      return null;
    }
  },
  set(key, value) {
    try {
      if (value === null || value === "") {
        window.localStorage.removeItem(`accelerator-sources.${key}`);
      } else {
        window.localStorage.setItem(`accelerator-sources.${key}`, value);
      }
    } catch (_error) {
      // Private browsing or disabled storage: preferences simply are not kept.
    }
  },
};

/* ---------- Shared helpers ---------- */

const origin = window.location.origin;
const host = window.location.host;
const protocolPrefix = `${window.location.protocol}//`;
const httpsPrefix = "https:" + "//";

const srStatus = $("#sr-status");
const announce = (message) => {
  if (!srStatus || !message) {
    return;
  }
  srStatus.textContent = "";
  window.requestAnimationFrame(() => {
    srStatus.textContent = message;
  });
};

const toast = (() => {
  const node = $("#toast");
  const text = $("#toast-text");
  const action = $("#toast-action");
  let timer = 0;
  let handler = null;
  action.addEventListener("click", () => {
    node.hidden = true;
    if (handler) {
      handler();
    }
  });
  return (message, options = {}) => {
    window.clearTimeout(timer);
    text.textContent = message;
    handler = options.onAction || null;
    action.hidden = !options.action;
    action.textContent = options.action || "";
    node.hidden = false;
    node.classList.remove("is-in");
    void node.offsetWidth;
    node.classList.add("is-in");
    timer = window.setTimeout(() => {
      node.hidden = true;
    }, options.duration || 2600);
  };
})();

const copyText = async (value) => {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(value);
      return true;
    } catch (_error) {
      // Fall through to the selection-based copy.
    }
  }
  const buffer = document.createElement("textarea");
  buffer.value = value;
  buffer.setAttribute("readonly", "");
  buffer.className = "copy-buffer";
  document.body.append(buffer);
  buffer.select();
  let copied = false;
  try {
    copied = document.execCommand("copy");
  } catch (_error) {
    copied = false;
  }
  buffer.remove();
  return copied;
};

const flashCopied = (button, ok) => {
  const label = button.querySelector("span") || button;
  if (!button.dataset.copyLabel) {
    button.dataset.copyLabel = label.textContent;
  }
  window.clearTimeout(Number(button.dataset.copyTimer || 0));
  label.textContent = ok ? pick("已复制", "Copied") : pick("复制失败", "Copy failed");
  button.dataset.state = ok ? "copied" : "failed";
  announce(ok ? pick("已复制到剪贴板", "Copied to clipboard") : pick("复制失败", "Copy failed"));
  button.dataset.copyTimer = String(window.setTimeout(() => {
    label.textContent = button.dataset.copyLabel;
    delete button.dataset.state;
  }, 1600));
};

const copyButton = (value) => {
  const button = $("[data-copy]").cloneNode(true);
  button.removeAttribute("data-copy");
  delete button.dataset.state;
  delete button.dataset.copyLabel;
  button.querySelector("span").textContent = pick("复制", "Copy");
  button.addEventListener("click", () => copyFrom(button, value));
  return button;
};

const copyFrom = async (button, value) => {
  if (!value) {
    return false;
  }
  const ok = await copyText(value);
  flashCopied(button, ok);
  return ok;
};

const create = (tag, className, text) => {
  const node = document.createElement(tag);
  if (className) {
    node.className = className;
  }
  if (text !== undefined) {
    node.textContent = text;
  }
  return node;
};

const errorCodeReason = (code, status, availablePlatforms) => {
  switch (String(code || "").toUpperCase()) {
    case "IMAGE_NOT_FOUND":
      return pick("镜像或标签不存在（404）", "Image or tag not found (404)");
    case "AUTH_REQUIRED":
      return pick("镜像需要鉴权访问（401/403）", "Registry authentication required (401/403)");
    case "UPSTREAM_RATE_LIMITED":
      return pick("上游仓库触发限流（429），请稍后重试", "Upstream registry rate limited (429); try again later");
    case "PLATFORM_UNSUPPORTED": {
      const avail = Array.isArray(availablePlatforms) && availablePlatforms.length
        ? pick(`（可用：${availablePlatforms.join("、")}）`, ` (available: ${availablePlatforms.join(", ")})`)
        : "";
      return pick(`不支持所选架构${avail}`, `Requested platform is not supported${avail}`);
    }
    case "REGISTRY_UNSUPPORTED":
      return pick("包含暂不支持的镜像仓库", "Contains an unsupported container registry");
    case "RATE_LIMITED":
      return pick("测速请求过于频繁，请稍后再试", "Probe rate limited; please try again shortly");
    default:
      if (status === 404) return pick("镜像或标签不存在（404）", "Image or tag not found (404)");
      if (status === 401 || status === 403) return pick("需要鉴权访问（401/403）", "Authentication required (401/403)");
      if (status === 429) return pick("请求过于频繁（429），请稍后再试", "Too many requests (429); please try again later");
      return "";
  }
};

const friendlyError = (message, status, code, availablePlatforms) => {
  const coded = errorCodeReason(code, status, availablePlatforms);
  if (coded) {
    return coded;
  }
  const raw = String(message || "").toLowerCase();
  const table = [
    ["search query is required", pick("请输入要搜索的镜像名称。", "Please enter an image name to search.")],
    ["valid docker hub image is required", pick("请输入有效的 Docker Hub 镜像名，例如 nginx 或 bitnami/redis（不含标签）。", "Please enter a valid Docker Hub image name, e.g. nginx or bitnami/redis (without tag).")],
    ["catalog upstream failed", pick("暂时无法连接 Docker Hub，请稍后重试。", "Unable to reach Docker Hub right now. Please try again.")],
    ["catalog request failed", pick("暂时无法连接 Docker Hub，请稍后重试。", "Unable to reach Docker Hub right now. Please try again.")],
    ["requires 1-", pick("离线包需要 1 到 16 个镜像引用。", "Offline pack requires 1 to 16 image references.")],
    ["too many prepared downloads", pick("待下载的离线包过多，请几分钟后再试。", "Too many pending offline packs. Please try again in a few minutes.")],
    ["download token not found", pick("下载链接已失效，请重新生成。", "Download link expired. Please generate it again.")],
    ["unable to resolve image manifest", pick("有镜像无法解析，请检查名称、标签与架构。", "One or more image manifests could not be resolved. Check name, tag, and platform.")],
    ["unsupported registry", pick("包含暂不支持的镜像仓库。", "Contains an unsupported container registry.")],
    ["platform", pick("架构格式无效，请使用 os/arch 或 os/arch/variant。", "Invalid platform format. Use os/arch or os/arch/variant.")],
  ];
  const hit = table.find(([needle]) => raw.includes(needle));
  if (hit) {
    return hit[1];
  }
  if (status === 429) {
    return pick("请求过于频繁，请稍后再试。", "Too many requests. Please try again later.");
  }
  if (status >= 500) {
    return pick("服务暂时不可用，请稍后重试。", "Service temporarily unavailable. Please try again.");
  }
  return message
    ? pick(`请求失败：${message}`, `Request failed: ${message}`)
    : pick(`请求失败（HTTP ${status}）。`, `Request failed (HTTP ${status}).`);
};

const api = async (url, options = {}) => {
  let response;
  try {
    response = await fetch(url, options);
  } catch (error) {
    if (error && error.name === "AbortError") {
      throw error;
    }
    const netErr = new Error(pick("网络连接失败，请检查网络后重试。", "Network connection failed. Check your connection and try again."));
    netErr.code = "NETWORK_ERROR";
    throw netErr;
  }
  let payload = null;
  if (options.method !== "HEAD") {
    try {
      payload = await response.json();
    } catch (_error) {
      payload = null;
    }
  }
  if (!response.ok) {
    const code = (payload && payload.code) || response.headers.get("X-Accelerator-Error-Code") || "";
    const available = payload && payload.available_platforms;
    const rawMsg = payload && (payload.error || payload.message || payload.detail);
    const err = new Error(friendlyError(rawMsg, response.status, code, available));
    err.status = response.status;
    err.code = code;
    err.availablePlatforms = available;
    err.rawMessage = rawMsg;
    throw err;
  }
  return payload || {};
};

const setBusy = (button, busy, label) => {
  if (!button) {
    return;
  }
  const textNode = button.querySelector("span") || button;
  if (busy) {
    button.dataset.idleLabel = button.dataset.idleLabel || textNode.textContent;
    textNode.textContent = label || button.dataset.idleLabel;
  } else if (button.dataset.idleLabel) {
    textNode.textContent = button.dataset.idleLabel;
  }
  button.disabled = busy;
  button.setAttribute("aria-busy", busy ? "true" : "false");
};

const stateIcon = (kind) => {
  const icon = create("span", `${kind}__icon`);
  icon.innerHTML = kind === "ui-error-state"
    ? '<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M12 3.2 21 20H3L12 3.2Z" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/><path d="M12 9v4.4M12 16.8v.1" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>'
    : '<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5" stroke="currentColor" stroke-width="1.8"/><path d="m15.5 15.5 4.5 4.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>';
  return icon;
};

const renderState = (target, kind, title, message, actions = []) => {
  const box = create("div", kind);
  box.append(stateIcon(kind), create("p", `${kind}__title`, title), create("p", `${kind}__desc`, message));
  if (actions.length) {
    const bar = create("div", `${kind}__actions`);
    actions.forEach(({ label, primary, onClick }) => {
      const button = create("button", primary ? "ui-btn ui-btn--sm" : "ui-btn ui-btn--secondary ui-btn--sm", label);
      button.type = "button";
      button.addEventListener("click", onClick);
      bar.append(button);
    });
    box.append(bar);
  }
  target.replaceChildren(box);
};

const renderEmpty = (target, title, message, actions) => renderState(target, "ui-empty", title, message, actions);
const renderError = (target, title, message, actions) => renderState(target, "ui-error-state", title, message, actions);

const renderLoading = (target, message, count = 3, variant = "row") => {
  const wrap = create("div", "accel-loading");
  const line = create("div", "ui-loading");
  line.append(create("span", "ui-spinner"), create("span", "", message));
  wrap.append(line);
  if (variant === "chip") {
    wrap.classList.add("accel-loading--chips");
  }
  for (let index = 0; index < count; index += 1) {
    wrap.append(create("div", variant === "chip" ? "ui-skeleton accel-skeleton-chip" : "ui-skeleton accel-skeleton-row"));
  }
  target.replaceChildren(wrap);
};

/* ---------- Views ---------- */

const views = ["usage", "mirrors"];

const showView = (name, push = false) => {
  if (!views.includes(name)) {
    name = "usage";
  }
  $$("[data-panel]").forEach((panel) => {
    panel.hidden = panel.dataset.panel !== name;
  });
  $$("[data-view]").forEach((item) => {
    const active = item.dataset.view === name;
    item.setAttribute("aria-selected", active ? "true" : "false");
    item.setAttribute("tabindex", active ? "0" : "-1");
  });
  const hash = name === "usage" ? "" : `#${name}`;
  if (window.location.hash !== hash && !(hash === "" && window.location.hash === "#usage")) {
    window.history[push ? "pushState" : "replaceState"](null, "", hash || `${window.location.pathname}${window.location.search}`);
  }
};

$$("[data-view]").forEach((item) => {
  item.addEventListener("click", (event) => {
    event.preventDefault();
    const name = item.dataset.view;
    const changed = $(`[data-panel="${name}"]`).hidden;
    showView(name, changed);
    if (changed) {
      window.scrollTo(0, 0);
    }
  });
});

window.addEventListener("popstate", () => showView(window.location.hash.slice(1)));
showView(window.location.hash.slice(1));

document.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey) {
    return;
  }
  const active = document.activeElement;
  if (active && (active.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(active.tagName))) {
    return;
  }
  event.preventDefault();
  const target = $("#usage").hidden ? $("#query") : (convertMode === "batch" ? $("#batch-input") : $("#convert-input"));
  target.focus();
  target.select();
});

/* ---------- Dynamic sources & Connectivity probe ---------- */

let supportedHosts = [
  "github.com",
  "api.github.com",
  "codeload.github.com",
  "raw.githubusercontent.com",
  "gist.github.com",
  "gist.githubusercontent.com",
  "objects.githubusercontent.com",
  "release-assets.githubusercontent.com",
  "github.githubassets.com",
  "huggingface.co",
  "registry.npmjs.org",
  "pypi.org",
  "files.pythonhosted.org",
  "proxy.golang.org",
  "sum.golang.org",
  "index.crates.io",
  "static.crates.io",
];

let registryHosts = [
  "docker.io",
  "ghcr.io",
  "gcr.io",
  "quay.io",
  "registry.k8s.io",
  "mcr.microsoft.com",
  "nvcr.io",
  "lscr.io",
  "public.ecr.aws",
  "registry.gitlab.com",
];

const endpointDot = $("#endpoint-dot");
const endpointStatusLabel = $("#endpoint-status-label");
const endpointCaps = $("#endpoint-caps");
const probeBtn = $("#probe-btn");
const probeResults = $("#probe-results");
const dockerOtherRegistriesList = $("#docker-other-registries-list");

const probeState = {
  status: "idle",
  results: [],
  cached: false,
  errorCode: "",
  errorStatus: 0,
  errorMessage: "",
};

const renderEndpointStatus = () => {
  if (!endpointDot || !endpointStatusLabel) {
    return;
  }
  endpointDot.dataset.status = probeState.status;
  if (probeState.status === "idle") {
    endpointStatusLabel.textContent = pick(
      "当前域名即加速入口",
      "Current domain is your accelerator endpoint"
    );
    return;
  }
  if (probeState.status === "checking") {
    endpointStatusLabel.textContent = pick("正在检测各生态上游连通性与延迟…", "Probing upstream reachability and latency...");
    return;
  }
  if (probeState.status === "error") {
    endpointStatusLabel.textContent = probeState.errorCode || probeState.errorStatus
      ? friendlyError(probeState.errorMessage, probeState.errorStatus, probeState.errorCode)
      : pick("上游测速暂不可用，不影响链接转换与下载", "Upstream probe unavailable; link conversion still works");
    return;
  }
  const total = probeState.results.length;
  const okCount = probeState.results.filter((item) => item.ok).length;
  const cacheNote = probeState.cached ? pick("（缓存结果）", " (cached)") : "";
  if (okCount === total && total > 0) {
    endpointStatusLabel.textContent = pick(
      `全部 ${total} 个生态上游可达${cacheNote}`,
      `All ${total} upstream ecosystems reachable${cacheNote}`
    );
  } else {
    endpointStatusLabel.textContent = pick(
      `${okCount} / ${total} 个生态上游可达${cacheNote}`,
      `${okCount} / ${total} upstream ecosystems reachable${cacheNote}`
    );
  }
};

const probeBadgeClass = (item) => {
  if (!item.ok) {
    return "ui-badge ui-badge--danger accel-probe-chip";
  }
  if (item.latency_ms >= 800) {
    return "ui-badge ui-badge--danger accel-probe-chip";
  }
  if (item.latency_ms >= 300) {
    return "ui-badge ui-badge--warning accel-probe-chip";
  }
  return "ui-badge ui-badge--success accel-probe-chip";
};

const probeItemReason = (item) => {
  if (item.ok) {
    return `${item.latency_ms} ms`;
  }
  if (item.error === "timeout") {
    return pick("超时", "Timeout");
  }
  return pick("不可达", "Unreachable");
};

const renderProbeResults = () => {
  renderEndpointStatus();
  if (!probeResults) {
    return;
  }
  if (!probeState.results.length && probeState.status !== "error") {
    probeResults.hidden = true;
    probeResults.replaceChildren();
    return;
  }
  if (probeState.status === "error" && !probeState.results.length) {
    const badge = create("span", "ui-badge ui-badge--danger accel-probe-chip", friendlyError(probeState.errorMessage, probeState.errorStatus, probeState.errorCode));
    probeResults.replaceChildren(badge);
    probeResults.hidden = false;
    return;
  }
  probeResults.replaceChildren(...probeState.results.map((item) => {
    const badge = create("span", probeBadgeClass(item), `${item.label || item.id} · ${probeItemReason(item)}`);
    if (item.status_code) {
      badge.title = `HTTP ${item.status_code}`;
    }
    return badge;
  }));
  probeResults.hidden = false;
};

const runProbe = async () => {
  if (!probeBtn) {
    return;
  }
  probeState.status = "checking";
  probeState.errorCode = "";
  probeState.errorStatus = 0;
  probeState.errorMessage = "";
  renderEndpointStatus();
  setBusy(probeBtn, true, pick("测速中…", "Probing..."));
  try {
    const payload = await api("/api/probe");
    const list = Array.isArray(payload.results) ? payload.results : [];
    probeState.results = list;
    probeState.cached = Boolean(payload.cached);
    const okCount = list.filter((item) => item.ok).length;
    if (list.length === 0) {
      probeState.status = "error";
    } else if (okCount === list.length) {
      probeState.status = "ok";
    } else if (okCount > 0) {
      probeState.status = "degraded";
    } else {
      probeState.status = "error";
    }
    renderProbeResults();
    announce(endpointStatusLabel.textContent);
  } catch (error) {
    probeState.status = "error";
    probeState.results = [];
    probeState.errorCode = error.code || "";
    probeState.errorStatus = error.status || 0;
    probeState.errorMessage = error.rawMessage || error.message || "";
    renderProbeResults();
    announce(endpointStatusLabel.textContent);
  } finally {
    setBusy(probeBtn, false);
  }
};

if (probeBtn) {
  probeBtn.addEventListener("click", runProbe);
}

const syncDynamicSources = (payload) => {
  if (!payload || typeof payload !== "object") {
    return;
  }
  if (Array.isArray(payload.registries) && payload.registries.length) {
    registryHosts = payload.registries
      .map((item) => String((item && (item.name || item.id)) || "").toLowerCase())
      .filter(Boolean);
    if (dockerOtherRegistriesList) {
      const others = registryHosts.filter((item) => item !== "docker.io");
      dockerOtherRegistriesList.textContent = others.length ? others.join(pick("、", ", ")) : registryHosts.join(pick("、", ", "));
    }
  }
  if (Array.isArray(payload.ecosystems) && payload.ecosystems.length) {
    if (endpointCaps) {
      endpointCaps.replaceChildren(...payload.ecosystems.map((eco) => create("li", "", eco.label || eco.id)));
    }
    const proxyHosts = payload.ecosystems
      .filter((eco) => eco.kind === "proxy" && Array.isArray(eco.hosts))
      .flatMap((eco) => eco.hosts.map((item) => String(item).toLowerCase()));
    if (proxyHosts.length) {
      supportedHosts = Array.from(new Set(proxyHosts));
    }
  }
};

const loadSourcesManifest = async () => {
  try {
    const payload = await api("/api/sources");
    syncDynamicSources(payload);
  } catch (_error) {
    // Keep built-in defaults if /api/sources is unavailable.
  }
};

/* ---------- Ecosystem Quick-Reference Tabs ---------- */

const capGrid = $("#accel-caps");
const capTabs = $$("[data-cap-tab]");
const capSections = $$(".accel-cap[data-service]");

const showCapTab = (service, persist = true) => {
  const valid = ["docker", "github", "hf", "npm", "pypi", "goproxy", "cargo", "all"];
  const chosen = valid.includes(service) ? service : "docker";
  capTabs.forEach((btn) => {
    const active = btn.dataset.capTab === chosen;
    btn.setAttribute("aria-selected", active ? "true" : "false");
    btn.setAttribute("tabindex", active ? "0" : "-1");
  });
  if (capGrid) {
    capGrid.classList.toggle("is-all", chosen === "all");
  }
  capSections.forEach((sec) => {
    sec.hidden = chosen !== "all" && sec.dataset.service !== chosen;
  });
  if (persist) {
    store.set("eco", chosen);
  }
};

capTabs.forEach((btn, idx) => {
  btn.addEventListener("click", () => showCapTab(btn.dataset.capTab, true));
  btn.addEventListener("keydown", (event) => {
    if (event.key !== "ArrowRight" && event.key !== "ArrowLeft" && event.key !== "Home" && event.key !== "End") {
      return;
    }
    event.preventDefault();
    const nextIdx = event.key === "Home"
      ? 0
      : event.key === "End"
        ? capTabs.length - 1
        : (idx + (event.key === "ArrowRight" ? 1 : -1) + capTabs.length) % capTabs.length;
    const next = capTabs[nextIdx];
    if (next) {
      showCapTab(next.dataset.capTab, true);
      next.focus();
    }
  });
});

showCapTab(store.get("eco") || "docker", false);

/* ---------- Usage examples ---------- */

const examples = {
  "docker-pull": `docker pull ${host}/library/nginx:latest`,
  "docker-ghcr": `${host}/ghcr.io/owner/app:latest`,
  "docker-mirror": JSON.stringify({ "registry-mirrors": [origin] }, null, 2),
  "file-sample": `${origin}/github.com/owner/repo/releases/download/v1/file.zip`,
  "script-sample": `curl -fsSL ${origin}/raw.githubusercontent.com/owner/repo/main/install.sh | bash`,
  "clone-sample": `git clone ${origin}/github.com/owner/repo.git`,
  "git-insteadof": `git config --global url."${origin}/github.com/".insteadOf "${httpsPrefix}github.com/"\n# ${pick("恢复默认", "Reset")}: git config --global --unset-all url."${origin}/github.com/".insteadOf`,
  "hf-download": `curl -fLO ${origin}/huggingface.co/bert-base-uncased/resolve/main/config.json`,
  "hf-endpoint": `export HF_ENDPOINT=${origin}/huggingface.co`,
  "hf-clone": `git clone ${origin}/huggingface.co/bigscience/bloom-560m.git`,
  "npm-registry": `npm config set registry ${origin}/npm/`,
  "npm-once": `npm install <pkg> --registry=${origin}/npm/`,
  "npm-reset": "npm config delete registry",
  "pypi-global": `pip config set global.index-url ${origin}/pypi/simple`,
  "pypi-once": `pip install <pkg> -i ${origin}/pypi/simple`,
  "pypi-reset": "pip config unset global.index-url",
  "go-proxy": `go env -w GOPROXY=${origin}/goproxy,direct\ngo env -w GOSUMDB="sum.golang.org ${origin}/sum.golang.org"`,
  "go-reset": "go env -u GOPROXY GOSUMDB",
  "cargo-config": `[source.crates-io]\nreplace-with = "mirror"\n\n[source.mirror]\nregistry = "sparse+${origin}/cargo/"`,
  "offline-cli": "",
};

const fill = (name) => {
  $$(`[data-example="${name}"]`).forEach((node) => {
    node.textContent = examples[name];
  });
};

Object.keys(examples).forEach(fill);

const schemeNode = $("#current-scheme");
if (schemeNode) {
  schemeNode.textContent = protocolPrefix;
}

const hostBadge = $("#current-host");
if (hostBadge) {
  hostBadge.textContent = host;
}

const copyHost = $("#copy-host");
if (copyHost && hostBadge) {
  copyHost.addEventListener("click", () => copyFrom(copyHost, origin));
}

$$("[data-copy]").forEach((button) => {
  button.addEventListener("click", () => copyFrom(button, examples[button.dataset.copy]));
});

/* Docker OS switch */
let currentDaemonOs = "linux";
const daemonTargets = {
  linux: {
    path: "/etc/docker/daemon.json",
    apply: () => [
      pick("保存后执行 ", "After saving, run "),
      { code: "sudo systemctl restart docker" },
      pick(" 生效。", " to apply."),
    ],
  },
  windows: {
    path: "%USERPROFILE%\\.docker\\daemon.json",
    apply: () => [pick(
      "Docker Desktop 用户可在 Settings → Docker Engine 中合并这段配置，点击 Apply & restart。",
      "In Docker Desktop, merge this JSON under Settings → Docker Engine and click Apply & restart."
    )],
  },
  macos: {
    path: "~/.docker/daemon.json",
    apply: () => [pick(
      "Docker Desktop 用户可在 Settings → Docker Engine 中合并这段配置，点击 Apply & restart。",
      "In Docker Desktop, merge this JSON under Settings → Docker Engine and click Apply & restart."
    )],
  },
};

const showDaemonTarget = (os) => {
  currentDaemonOs = daemonTargets[os] ? os : "linux";
  const target = daemonTargets[currentDaemonOs];
  $$("[data-os]").forEach((button) => button.setAttribute("aria-pressed", button.dataset.os === currentDaemonOs ? "true" : "false"));
  $("#daemon-path").textContent = target.path;
  const parts = target.apply().map((part) => (typeof part === "string" ? document.createTextNode(part) : create("code", "", part.code)));
  parts.push(document.createTextNode(pick(" 镜像源只作用于 Docker Hub，其它仓库请用上面的域名前缀。", " Registry mirrors apply to Docker Hub only; use the domain prefix above for other registries.")));
  $("#daemon-apply").replaceChildren(...parts);
};

$$("[data-os]").forEach((button) => {
  button.addEventListener("click", () => showDaemonTarget(button.dataset.os));
});
showDaemonTarget("linux");

/* Hugging Face shell switch */
let currentHfShell = "sh";
const hfShellTargets = {
  sh: `export HF_ENDPOINT=${origin}/huggingface.co`,
  pwsh: `$env:HF_ENDPOINT="${origin}/huggingface.co"`,
  cmd: `set HF_ENDPOINT=${origin}/huggingface.co`,
};

const showHfShell = (shell) => {
  currentHfShell = hfShellTargets[shell] ? shell : "sh";
  $$("[data-shell]").forEach((button) => button.setAttribute("aria-pressed", button.dataset.shell === currentHfShell ? "true" : "false"));
  examples["hf-endpoint"] = hfShellTargets[currentHfShell];
  fill("hf-endpoint");
};

$$("[data-shell]").forEach((button) => {
  button.addEventListener("click", () => showHfShell(button.dataset.shell));
});

/* npm package manager switch */
let currentPm = "npm";
const pmTargets = {
  npm: {
    registry: `npm config set registry ${origin}/npm/`,
    once: `npm install <pkg> --registry=${origin}/npm/`,
    reset: "npm config delete registry",
  },
  pnpm: {
    registry: `pnpm config set registry ${origin}/npm/`,
    once: `pnpm add <pkg> --registry=${origin}/npm/`,
    reset: "pnpm config delete registry",
  },
  yarn: {
    registry: `yarn config set npmRegistryServer ${origin}/npm/`,
    once: `YARN_NPM_REGISTRY_SERVER=${origin}/npm/ yarn add <pkg>`,
    reset: "yarn config unset npmRegistryServer",
  },
};

const showPackageManager = (pm) => {
  currentPm = pmTargets[pm] ? pm : "npm";
  const target = pmTargets[currentPm];
  $$("[data-pm]").forEach((button) => button.setAttribute("aria-pressed", button.dataset.pm === currentPm ? "true" : "false"));
  examples["npm-registry"] = target.registry;
  examples["npm-once"] = target.once;
  examples["npm-reset"] = target.reset;
  fill("npm-registry");
  fill("npm-once");
  fill("npm-reset");
};

$$("[data-pm]").forEach((button) => {
  button.addEventListener("click", () => showPackageManager(button.dataset.pm));
});

/* PyPI tool switch */
let currentPyTool = "pip";
const pyToolTargets = {
  pip: {
    global: `pip config set global.index-url ${origin}/pypi/simple`,
    once: `pip install <pkg> -i ${origin}/pypi/simple`,
    reset: "pip config unset global.index-url",
  },
  uv: {
    global: `export UV_DEFAULT_INDEX=${origin}/pypi/simple`,
    once: `uv pip install <pkg> --index-url ${origin}/pypi/simple`,
    reset: "unset UV_DEFAULT_INDEX",
  },
};

const showPyTool = (tool) => {
  currentPyTool = pyToolTargets[tool] ? tool : "pip";
  const target = pyToolTargets[currentPyTool];
  $$("[data-py]").forEach((button) => button.setAttribute("aria-pressed", button.dataset.py === currentPyTool ? "true" : "false"));
  examples["pypi-global"] = target.global;
  examples["pypi-once"] = target.once;
  examples["pypi-reset"] = target.reset;
  fill("pypi-global");
  fill("pypi-once");
  fill("pypi-reset");
};

$$("[data-py]").forEach((button) => {
  button.addEventListener("click", () => showPyTool(button.dataset.py));
});

/* Go proxy shell switch */
let currentGoShell = "env";
const goShellTargets = {
  env: {
    proxy: `go env -w GOPROXY=${origin}/goproxy,direct\ngo env -w GOSUMDB="sum.golang.org ${origin}/sum.golang.org"`,
    reset: "go env -u GOPROXY GOSUMDB",
  },
  sh: {
    proxy: `export GOPROXY=${origin}/goproxy,direct\nexport GOSUMDB="sum.golang.org ${origin}/sum.golang.org"`,
    reset: "unset GOPROXY GOSUMDB",
  },
  pwsh: {
    proxy: `$env:GOPROXY="${origin}/goproxy,direct"\n$env:GOSUMDB="sum.golang.org ${origin}/sum.golang.org"`,
    reset: "Remove-Item Env:GOPROXY, Env:GOSUMDB -ErrorAction SilentlyContinue",
  },
};

const showGoShell = (shell) => {
  currentGoShell = goShellTargets[shell] ? shell : "env";
  const target = goShellTargets[currentGoShell];
  $$("[data-go-shell]").forEach((button) => button.setAttribute("aria-pressed", button.dataset.goShell === currentGoShell ? "true" : "false"));
  examples["go-proxy"] = target.proxy;
  examples["go-reset"] = target.reset;
  fill("go-proxy");
  fill("go-reset");
};

$$("[data-go-shell]").forEach((button) => {
  button.addEventListener("click", () => showGoShell(button.dataset.goShell));
});

/* ---------- Converter ---------- */

const hostMap = {
  "www.github.com": "github.com",
  "hf.co": "huggingface.co",
  "www.huggingface.co": "huggingface.co",
  "github": "github.com",
  "github-api": "api.github.com",
  "github-raw": "raw.githubusercontent.com",
  "github-gist": "gist.github.com",
  "huggingface": "huggingface.co",
  "npm": "registry.npmjs.org",
  "pypi": "pypi.org",
  "goproxy": "proxy.golang.org",
  "cargo": "index.crates.io",
};

const imagePattern = /^(?:[a-z0-9]+(?:[.-][a-z0-9]+)*(?::\d+)?\/)?[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*(?:\/[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*)*(?::[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?(?:@sha256:[a-f0-9]{64})?$/;
const npmPkgPattern = /^(?:@[a-z0-9][a-z0-9._-]*\/)?[a-z0-9][a-z0-9._-]*(?:@[^\s]+)?$/i;
const pyPkgPattern = /^[a-z0-9][a-z0-9._-]*(?:\[[a-z0-9,._-]+\])?(?:[=<>!~]=?[^\s]+)?$/i;
const cargoPkgPattern = /^[a-z0-9][a-z0-9_-]*(?:@[^\s]+)?$/i;

const convertInput = $("#convert-input");
const convertSnippet = $("#convert-snippet");
const convertResult = $("#convert-result");
const convertCopy = $("#convert-copy");
const convertHint = $("#convert-hint");
const convertNote = $("#convert-note");
const convertKind = $("#convert-kind");
const convertFormats = $("#convert-formats");
const convertOpen = $("#convert-open");
const convertAdd = $("#convert-add");
const convertClear = $("#convert-clear");
const convertIdle = $("#convert-idle");
const convertPaste = $("#convert-paste");
const convertRecent = $("#convert-recent");
const singleModePane = $("#single-mode-pane");
const batchModePane = $("#batch-mode-pane");
const batchInput = $("#batch-input");
const batchSnippet = $("#batch-snippet");
const batchResult = $("#batch-result");
const batchCopy = $("#batch-copy");
const batchSummary = $("#batch-summary");
const batchSkippedBadge = $("#batch-skipped-badge");
const batchSkippedNote = $("#batch-skipped-note");
const batchClear = $("#batch-clear");
const batchSample = $("#batch-sample");

let convertMode = "single";
let batchFormat = "auto";

const normalizeSourceUrl = (value) => value.trim()
  .replace(/^[a-z][a-z0-9+.-]*:\/+/i, "")
  .replace(/^\/+/, "");

const stripWrappingQuotes = (value) => value.replace(/^['"`]+|['"`]+$/g, "");

const gitCloneValueFlags = new Set([
  "-b", "--branch", "--depth", "-o", "--origin", "--reference", "--reference-if-able",
  "-c", "--config", "-j", "--jobs", "-u", "--upload-pack", "--separate-git-dir",
  "--filter", "--shallow-since", "--shallow-exclude", "--template", "--bundle-uri",
]);

const extractCommandTarget = (raw) => {
  const value = raw.trim();
  const pull = value.match(/^(?:sudo\s+)?(?:docker|podman|nerdctl)\s+(?:image\s+)?pull\s+(.+)$/i);
  if (pull) {
    const tokens = pull[1].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    return { value: stripWrappingQuotes(tokens[tokens.length - 1] || ""), preferredFormat: "pull", extracted: pick("已从拉取命令提取镜像引用。", "Extracted image reference from pull command.") };
  }
  const clone = value.match(/^(?:git)\s+clone\s+(.+)$/i);
  if (clone) {
    const tokens = clone[1].trim().split(/\s+/);
    let candidate = "";
    for (let index = 0; index < tokens.length; index += 1) {
      const token = stripWrappingQuotes(tokens[index]);
      if (token === "--") {
        candidate = stripWrappingQuotes(tokens[index + 1] || "");
        break;
      }
      if (gitCloneValueFlags.has(token)) {
        index += 1;
        continue;
      }
      if (token.startsWith("-")) {
        continue;
      }
      candidate = token;
      break;
    }
    return { value: candidate, preferredFormat: "clone", extracted: pick("已从 git clone 命令提取仓库地址。", "Extracted repository URL from git clone command.") };
  }
  const download = value.match(/^(?:sudo\s+)?(curl|wget)\s+(.+)$/i);
  if (download) {
    const tool = download[1].toLowerCase();
    const beforePipe = download[2].split("|")[0].trim();
    const tokens = beforePipe.split(/\s+/);
    const candidate = tokens.find((token) => {
      const clean = stripWrappingQuotes(token);
      return !clean.startsWith("-") && (/^[a-z][a-z0-9+.-]*:\/\//i.test(clean) || /\.[a-z]{2,}\//i.test(clean));
    }) || "";
    const piped = /\|\s*(?:sudo\s+)?(?:ba|z|da|a)?sh\b/i.test(value);
    return {
      value: stripWrappingQuotes(candidate),
      preferredFormat: piped ? "script" : tool,
      extracted: pick(`已从 ${tool} 命令提取目标地址。`, `Extracted target URL from ${tool} command.`),
    };
  }
  const npmCmd = value.match(/^(npm|pnpm|yarn)\s+(?:i|install|add)\s+(.+)$/i);
  if (npmCmd) {
    const tokens = npmCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => npmPkgPattern.test(token))) {
      return { npmCommand: { pm: npmCmd[1].toLowerCase(), pkgs: tokens.join(" ") } };
    }
  }
  const pyCmd = value.match(/^(?:python3?\s+-m\s+)?(pip3?|uv\s+pip)\s+install\s+(.+)$/i);
  if (pyCmd) {
    const tokens = pyCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => pyPkgPattern.test(token))) {
      return { pyCommand: { tool: pyCmd[1].toLowerCase().startsWith("uv") ? "uv" : "pip", pkgs: tokens.join(" ") } };
    }
  }
  const goCmd = value.match(/^go\s+(get|install)\s+(.+)$/i);
  if (goCmd) {
    const tokens = goCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length) {
      return { goCommand: { action: goCmd[1].toLowerCase(), mod: tokens[0] } };
    }
  }
  const cargoCmd = value.match(/^cargo\s+(add|install)\s+(.+)$/i);
  if (cargoCmd) {
    const tokens = cargoCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => cargoPkgPattern.test(token))) {
      return { cargoCommand: { action: cargoCmd[1].toLowerCase(), pkgs: tokens.join(" ") } };
    }
  }
  return { value };
};

const unwrapAcceleratedTarget = (rawTarget) => {
  let target = rawTarget;
  const hostPrefix = `${host.toLowerCase()}/`;
  if (target.toLowerCase().startsWith(hostPrefix)) {
    target = target.slice(host.length + 1);
  }
  target = target.replace(/^proxy\//i, "");
  target = target.replace(/^https?:\/+/i, "");
  return target;
};

const analyzeSource = (raw) => {
  const command = extractCommandTarget(raw);
  if (command.npmCommand) {
    const { pm, pkgs } = command.npmCommand;
    return {
      kind: "npm",
      label: pick("npm 包", "npm Package"),
      pkg: pkgs,
      pm,
      url: `${origin}/npm/`,
      notes: [pick("单次安装已指向当前 npm 加速源。", "One-off install points to this npm mirror.")],
    };
  }
  if (command.pyCommand) {
    const { tool, pkgs } = command.pyCommand;
    return {
      kind: "pypi",
      label: pick("PyPI 包", "PyPI Package"),
      pkg: pkgs,
      tool,
      url: `${origin}/pypi/simple`,
      notes: [pick("已生成当前 PyPI 镜像源的安装命令。", "Generated install command pointing to this PyPI mirror.")],
    };
  }
  if (command.goCommand) {
    const { action, mod } = command.goCommand;
    return {
      kind: "go",
      label: pick("Go 模块", "Go Module"),
      mod,
      action,
      url: `${origin}/goproxy`,
      notes: [pick("已带入当前 GOPROXY 加速环境变量。", "Includes GOPROXY pointing to this domain.")],
    };
  }
  if (command.cargoCommand) {
    const { action, pkgs } = command.cargoCommand;
    return {
      kind: "cargo",
      label: pick("Cargo Crate", "Cargo Crate"),
      pkg: pkgs,
      action,
      url: `${origin}/cargo/`,
      notes: [pick("先配置 Cargo sparse 镜像源，再执行 cargo 命令即可走当前域名加速。", "Configure the Cargo sparse mirror first, then run the cargo command through this domain.")],
    };
  }

  const value = command.value || "";
  const hadScheme = /^[a-z][a-z0-9+.-]*:\/\//i.test(value);
  const target = unwrapAcceleratedTarget(normalizeSourceUrl(value));
  if (!target) {
    return null;
  }
  const slash = target.indexOf("/");
  let name = (slash < 0 ? target : target.slice(0, slash)).toLowerCase();
  let path = slash < 0 ? "" : target.slice(slash);
  const unmappedName = name;
  if (hostMap[name] && (slash >= 0 || hadScheme)) {
    name = hostMap[name];
  }
  const notes = command.extracted ? [command.extracted] : [];

  if (name === "www.npmjs.com" || name === "npmjs.com") {
    const cleanSegments = path.split(/[?#]/)[0].split("/").filter(Boolean);
    if (cleanSegments[0] === "package" && cleanSegments.length >= 2) {
      const pkg = cleanSegments[1].startsWith("@") && cleanSegments[2]
        ? `${cleanSegments[1]}/${cleanSegments[2]}`
        : cleanSegments[1];
      return {
        kind: "npm",
        label: pick("npm 包", "npm Package"),
        pkg,
        pm: "npm",
        url: `${origin}/npm/${pkg}`,
        notes: [pick("已识别 npmjs 包页面，生成当前加速源的安装命令。", "Detected npmjs package page; generated install command for this mirror.")],
      };
    }
  }

  if (name === "pypi.org" || name === "www.pypi.org") {
    const cleanSegments = path.split(/[?#]/)[0].split("/").filter(Boolean);
    if (cleanSegments[0] === "project" && cleanSegments[1]) {
      return {
        kind: "pypi",
        label: pick("PyPI 包", "PyPI Package"),
        pkg: cleanSegments[1],
        tool: "pip",
        url: `${origin}/pypi/simple/${cleanSegments[1]}/`,
        notes: [pick("已识别 PyPI 项目页，生成当前加速源的 pip 安装命令。", "Detected PyPI project page; generated pip install command for this mirror.")],
      };
    }
  }

  if (name === "crates.io" || name === "www.crates.io") {
    const cleanSegments = path.split(/[?#]/)[0].split("/").filter(Boolean);
    if (cleanSegments[0] === "crates" && cleanSegments[1]) {
      return {
        kind: "cargo",
        label: pick("Cargo Crate", "Cargo Crate"),
        pkg: cleanSegments[1],
        url: `${origin}/cargo/`,
        notes: [pick("已识别 crates.io 包页面，可搭配 Cargo sparse 镜像源使用。", "Detected crates.io page; use with Cargo sparse mirror configuration.")],
      };
    }
  }

  const looksLikeImage = imagePattern.test(target.toLowerCase());
  const bareName = slash < 0 ? unmappedName.split(/[@:]/)[0] : unmappedName;
  const isUnqualifiedDockerHub = !hadScheme
    && bareName !== "localhost"
    && !hostMap[bareName]
    && looksLikeImage
    && (slash < 0
      ? !bareName.includes(".")
      : (!unmappedName.includes(".") && !unmappedName.includes(":")));
  if (registryHosts.includes(unmappedName) || isUnqualifiedDockerHub) {
    if (!looksLikeImage || (registryHosts.includes(unmappedName) && !path)) {
      return { kind: "invalid", message: pick("镜像引用格式不正确，例如 nginx:latest 或 ghcr.io/owner/app:1.0。", "Invalid image reference format, e.g. nginx:latest or ghcr.io/owner/app:1.0.") };
    }
    return {
      kind: "image",
      label: registryHosts.includes(unmappedName) ? pick(`${unmappedName} 镜像`, `${unmappedName} Image`) : pick("Docker Hub 镜像", "Docker Hub Image"),
      ref: target,
      notes,
      preferredFormat: command.preferredFormat,
    };
  }

  if (!supportedHosts.includes(name)) {
    if (/\s/.test(target) || !/[.:]/.test(name)) {
      return { kind: "invalid", message: pick("无法识别输入。请粘贴 GitHub、Hugging Face、npm、PyPI、Go、Cargo 链接，或 nginx:latest 这样的镜像名。", "Unrecognized input. Paste a GitHub, Hugging Face, npm, PyPI, Go, or Cargo URL, or an image name like nginx:latest.") };
    }
    if (!hadScheme && looksLikeImage && /:[^/]+$/.test(target)) {
      return { kind: "invalid", message: pick(`暂不支持 ${name} 镜像仓库，可用：${registryHosts.join("、")}。`, `Registry ${name} is not supported. Supported: ${registryHosts.join(", ")}.`) };
    }
    return { kind: "invalid", message: pick(`暂不支持 ${name || "该地址"}。可加速 GitHub、Hugging Face、npm、PyPI、Go Proxy、Cargo 与已启用的公共容器仓。`, `Host ${name || "entered"} is not supported. Supports GitHub, Hugging Face, npm, PyPI, Go Proxy, Cargo, and enabled container registries.`) };
  }

  let kind = "file";
  let label = pick("GitHub 文件", "GitHub File");
  if (name === "huggingface.co") label = "Hugging Face";
  else if (name === "registry.npmjs.org") label = pick("npm 资源", "npm Resource");
  else if (name === "pypi.org" || name === "files.pythonhosted.org") label = pick("PyPI 资源", "PyPI Resource");
  else if (name === "proxy.golang.org" || name === "sum.golang.org") label = pick("Go 模块资源", "Go Proxy Resource");
  else if (name === "index.crates.io" || name === "static.crates.io") label = pick("Cargo 资源", "Cargo Resource");

  const pathOnly = path.split(/[?#]/)[0];
  const segments = pathOnly.split("/").filter(Boolean);
  let hfRepo = "";
  let scriptExt = "";

  if (name === "github.com" && segments.length >= 4 && segments[2] === "blob") {
    name = "raw.githubusercontent.com";
    path = `/${[segments[0], segments[1], ...segments.slice(3)].join("/")}${path.slice(pathOnly.length)}`;
    notes.push(pick("网页地址已转换为 raw 文件地址。", "Converted blob URL to raw file URL."));
  } else if (name === "github.com" && (segments.length === 2 || (segments.length >= 3 && segments[2] === "tree"))) {
    kind = "repo";
    label = pick("GitHub 仓库", "GitHub Repo");
    path = `/${segments[0]}/${segments[1].replace(/\.git$/i, "")}.git`;
  } else if (name === "huggingface.co" && segments.includes("blob")) {
    path = path.replace("/blob/", "/resolve/");
    notes.push(pick("网页地址已转换为 resolve 下载地址。", "Converted blob URL to resolve download URL."));
  } else if (
    name === "huggingface.co"
    && (segments.length === 2 || (segments.length === 3 && (segments[0] === "datasets" || segments[0] === "spaces")))
  ) {
    kind = "hf-repo";
    label = segments[0] === "datasets" ? pick("Hugging Face 数据集", "Hugging Face Dataset") : pick("Hugging Face 模型", "Hugging Face Model");
    const isDataset = segments[0] === "datasets";
    hfRepo = isDataset ? `${segments[1]}/${segments[2].replace(/\.git$/i, "")}` : `${segments[0]}/${segments[1].replace(/\.git$/i, "")}`;
    path = `/${segments.slice(0, isDataset ? 3 : 2).join("/").replace(/\.git$/i, "")}.git`;
  }

  const finalPathOnly = path.split(/[?#]/)[0];
  if (kind === "file" && (name.includes("github") || name === "huggingface.co") && /\.(sh|ps1)$/i.test(finalPathOnly)) {
    scriptExt = finalPathOnly.slice(finalPathOnly.lastIndexOf(".")).toLowerCase();
    kind = "script";
    label = name === "huggingface.co" ? pick("Hugging Face 脚本", "Hugging Face Script") : pick("GitHub 脚本", "GitHub Script");
    notes.push(pick("检测到安装脚本，服务端下载时会自动改写其中的 GitHub / Hugging Face 等直链。", "Install script detected; direct GitHub / Hugging Face links inside will be rewritten automatically."));
  }

  return {
    kind,
    label,
    url: `${origin}/${name}${path}`,
    hfRepo,
    isDataset: name === "huggingface.co" && segments[0] === "datasets",
    scriptExt,
    notes,
    preferredFormat: command.preferredFormat,
  };
};

const getFormatsFor = (kind) => ({
  file: [["link", pick("链接", "URL")], ["curl", "curl"], ["wget", "wget"]],
  script: [["script", pick("运行脚本", "Run Script")], ["link", pick("链接", "URL")], ["curl", "curl"], ["wget", "wget"]],
  repo: [["clone", "git clone"], ["link", pick("链接", "URL")]],
  "hf-repo": [["hf", "hf download"], ["clone", "git clone"], ["link", pick("链接", "URL")]],
  image: [["pull", pick("拉取命令", "Pull Command")], ["ref", pick("镜像地址", "Image Ref")], ["retag", pick("拉取并还原标签", "Pull & Retag")]],
  npm: [["install", pick("单次安装", "One-off Install")], ["registry", pick("设为全局源", "Global Registry")]],
  pypi: [["install", pick("单次安装", "One-off Install")], ["global", pick("设为全局源", "Global Mirror")]],
  go: [["cmd", pick("加速命令", "Go Command")], ["env", pick("全局配置", "go env")]],
  cargo: [["config", pick("镜像配置", "Cargo Config")], ["add", "cargo add"]],
}[kind] || []);

const chosenFormat = {
  file: "link",
  script: "script",
  repo: "clone",
  "hf-repo": "hf",
  image: "pull",
  npm: "install",
  pypi: "install",
  go: "cmd",
  cargo: "config",
};

const quote = (value) => (/[\s&;|<>()$`'"!*?]/.test(value) ? `"${value.replace(/(["\\$`])/g, "\\$1")}"` : value);

const outputFor = (result, format) => {
  if (result.kind === "image") {
    const reference = `${host}/${result.ref}`;
    if (format === "ref") return reference;
    if (format === "retag") return `docker pull ${reference} && docker tag ${reference} ${result.ref}`;
    return `docker pull ${reference}`;
  }
  if (result.kind === "npm") {
    if (format === "registry") {
      return `${result.pm === "yarn" ? "yarn config set npmRegistryServer" : `${result.pm || "npm"} config set registry`} ${origin}/npm/`;
    }
    if (result.pm === "pnpm") return `pnpm add ${result.pkg} --registry=${origin}/npm/`;
    if (result.pm === "yarn") return `YARN_NPM_REGISTRY_SERVER=${origin}/npm/ yarn add ${result.pkg}`;
    return `npm install ${result.pkg} --registry=${origin}/npm/`;
  }
  if (result.kind === "pypi") {
    if (format === "global") {
      return result.tool === "uv"
        ? `export UV_DEFAULT_INDEX=${origin}/pypi/simple`
        : `pip config set global.index-url ${origin}/pypi/simple`;
    }
    return result.tool === "uv"
      ? `uv pip install ${result.pkg} --index-url ${origin}/pypi/simple`
      : `pip install ${result.pkg} -i ${origin}/pypi/simple`;
  }
  if (result.kind === "go") {
    if (format === "env") return `go env -w GOPROXY=${origin}/goproxy,direct`;
    return `GOPROXY=${origin}/goproxy,direct go ${result.action || "get"} ${result.mod}`;
  }
  if (result.kind === "cargo") {
    if (format === "add") return `cargo ${result.action || "add"} ${result.pkg}`;
    return examples["cargo-config"];
  }
  if (result.kind === "hf-repo") {
    if (format === "hf") {
      const flag = result.isDataset ? " --repo-type dataset" : "";
      return `HF_ENDPOINT=${origin}/huggingface.co hf download${flag} ${result.hfRepo}`;
    }
    if (format === "clone") return `git clone ${result.url}`;
    return result.url;
  }
  if (format === "script") {
    return result.scriptExt === ".ps1"
      ? `irm ${quote(result.url)} | iex`
      : `curl -fsSL ${quote(result.url)} | bash`;
  }
  if (format === "curl") return `curl -fLO ${quote(result.url)}`;
  if (format === "wget") return `wget ${quote(result.url)}`;
  if (format === "clone") return `git clone ${result.url}`;
  return result.url;
};

let currentConversion = null;

/* Recent conversions */
const loadRecent = () => {
  try {
    const parsed = JSON.parse(store.get("recent") || "[]");
    return Array.isArray(parsed) ? parsed.filter((item) => typeof item === "string" && item.trim()).slice(0, 4) : [];
  } catch (_error) {
    return [];
  }
};

let recentItems = loadRecent();

const shortLabel = (raw) => {
  const clean = normalizeSourceUrl(raw.trim());
  const parts = clean.split("/").filter(Boolean);
  if (parts.length >= 2) {
    return parts.slice(-2).join("/");
  }
  return clean.length > 26 ? `${clean.slice(0, 24)}…` : clean;
};

const renderRecent = () => {
  if (!convertRecent) return;
  if (!recentItems.length) {
    convertRecent.hidden = true;
    convertRecent.replaceChildren();
    return;
  }
  const nodes = [create("span", "sample-label", pick("最近", "Recent"))];
  recentItems.forEach((value) => {
    const chip = create("button", "sample-chip recent-chip", shortLabel(value));
    chip.type = "button";
    chip.title = value;
    chip.addEventListener("click", () => {
      convertInput.value = value;
      $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
      updateConversion(true);
      convertInput.focus();
    });
    nodes.push(chip);
  });
  const clearBtn = create("button", "recent-clear", pick("清除", "Clear"));
  clearBtn.type = "button";
  clearBtn.addEventListener("click", () => {
    recentItems = [];
    store.set("recent", "");
    renderRecent();
  });
  nodes.push(clearBtn);
  convertRecent.replaceChildren(...nodes);
  convertRecent.hidden = false;
};

const rememberRecent = (raw) => {
  const value = raw.trim();
  if (!value) return;
  recentItems = [value, ...recentItems.filter((item) => item !== value)].slice(0, 4);
  store.set("recent", JSON.stringify(recentItems));
  renderRecent();
};

const renderFormats = (result) => {
  const options = getFormatsFor(result.kind);
  convertFormats.replaceChildren(...options.map(([value, label]) => {
    const button = create("button", "", label);
    button.type = "button";
    button.dataset.format = value;
    button.setAttribute("aria-pressed", chosenFormat[result.kind] === value ? "true" : "false");
    button.addEventListener("click", () => {
      chosenFormat[result.kind] = value;
      updateConversion(false);
    });
    return button;
  }));
};

const badgeKindFor = (result) => {
  if (result.kind === "image") return "image";
  if (result.kind === "hf-repo" || result.label.startsWith("Hugging Face")) return "model";
  if (result.kind === "npm" || result.label.startsWith("npm")) return "npm";
  if (result.kind === "pypi") return "pypi";
  if (result.kind === "go") return "go";
  if (result.kind === "cargo") return "cargo";
  return "file";
};

const updateConversion = (respectPreferred = true) => {
  if (convertMode === "batch") {
    updateBatchConversion();
    return;
  }
  if (batchSnippet) batchSnippet.hidden = true;
  const raw = convertInput.value;
  convertClear.hidden = !raw;
  const result = raw.trim() ? analyzeSource(raw) : null;
  currentConversion = result && result.kind !== "invalid" ? result : null;
  convertHint.hidden = !result || result.kind !== "invalid";
  if (result && result.kind === "invalid") {
    convertHint.textContent = result.message;
  }
  if (!currentConversion) {
    convertSnippet.hidden = true;
    convertIdle.hidden = false;
    convertNote.hidden = true;
    convertCopy.disabled = true;
    convertResult.textContent = "";
    return;
  }
  const available = getFormatsFor(currentConversion.kind);
  if (respectPreferred && currentConversion.preferredFormat && available.some(([key]) => key === currentConversion.preferredFormat)) {
    chosenFormat[currentConversion.kind] = currentConversion.preferredFormat;
  }
  if (!available.some(([key]) => key === chosenFormat[currentConversion.kind]) && available.length) {
    chosenFormat[currentConversion.kind] = available[0][0];
  }
  const output = outputFor(currentConversion, chosenFormat[currentConversion.kind]);
  convertResult.textContent = output;
  convertKind.textContent = currentConversion.label;
  convertKind.dataset.kind = badgeKindFor(currentConversion);
  renderFormats(currentConversion);
  // Hide "Open" for non-browsable endpoints (.git repos, images, package managers).
  convertOpen.hidden = ["image", "npm", "repo", "hf-repo", "pypi", "go", "cargo"].includes(currentConversion.kind);
  convertOpen.href = currentConversion.url || "#";
  convertAdd.hidden = currentConversion.kind !== "image";
  const notes = currentConversion.notes || [];
  convertNote.hidden = notes.length === 0;
  convertNote.textContent = notes.join(" ");
  convertSnippet.hidden = false;
  convertIdle.hidden = true;
  convertCopy.disabled = false;
};

const batchLineOutput = (parsed) => {
  if (batchFormat === "url") {
    if (parsed.kind === "image") return `${host}/${parsed.ref}`;
    return parsed.url || outputFor(parsed, getFormatsFor(parsed.kind)[0]?.[0]);
  }
  if (batchFormat === "download") {
    if (parsed.kind === "file") return outputFor(parsed, "curl");
    if (parsed.kind === "script") return outputFor(parsed, "script");
    if (parsed.kind === "repo" || parsed.kind === "hf-repo") return outputFor(parsed, "clone");
    if (parsed.kind === "image") return outputFor(parsed, "pull");
    return outputFor(parsed, getFormatsFor(parsed.kind)[0]?.[0]);
  }
  const preferred = parsed.preferredFormat && getFormatsFor(parsed.kind).some(([k]) => k === parsed.preferredFormat)
    ? parsed.preferredFormat
    : getFormatsFor(parsed.kind)[0]?.[0];
  return outputFor(parsed, preferred);
};

const updateBatchConversion = () => {
  if (!batchInput || !batchSnippet) return;
  convertSnippet.hidden = true;
  const rawLines = batchInput.value.split(/\r?\n/).map((line) => line.trim()).filter(Boolean);
  if (batchClear) batchClear.hidden = rawLines.length === 0;
  if (!rawLines.length) {
    batchSnippet.hidden = true;
    convertIdle.hidden = false;
    batchCopy.disabled = true;
    batchResult.textContent = "";
    return;
  }
  const converted = [];
  const skipped = [];
  rawLines.forEach((line, index) => {
    const parsed = analyzeSource(line);
    if (!parsed || parsed.kind === "invalid") {
      skipped.push({ line: index + 1, raw: line });
      return;
    }
    converted.push(batchLineOutput(parsed));
  });
  batchSummary.textContent = pick(`已转换 ${converted.length} 条`, `Converted ${converted.length}`);
  if (skipped.length) {
    batchSkippedBadge.textContent = pick(`跳过 ${skipped.length} 条`, `Skipped ${skipped.length}`);
    batchSkippedBadge.hidden = false;
    batchSkippedNote.textContent = pick(
      `第 ${skipped.map((item) => item.line).join("、")} 行暂不支持或格式无效，已自动跳过。`,
      `Line(s) ${skipped.map((item) => item.line).join(", ")} unsupported or invalid and skipped.`
    );
    batchSkippedNote.hidden = false;
  } else {
    batchSkippedBadge.hidden = true;
    batchSkippedNote.hidden = true;
  }
  batchResult.textContent = converted.join("\n");
  batchCopy.disabled = converted.length === 0;
  batchSnippet.hidden = false;
  convertIdle.hidden = true;
};

const setConvertMode = (mode) => {
  convertMode = mode === "batch" ? "batch" : "single";
  $$("[data-convert-mode]").forEach((button) => {
    button.setAttribute("aria-pressed", button.dataset.convertMode === convertMode ? "true" : "false");
  });
  if (singleModePane) singleModePane.hidden = convertMode !== "single";
  if (batchModePane) batchModePane.hidden = convertMode !== "batch";
  updateConversion(true);
};

$$("[data-convert-mode]").forEach((button) => {
  button.addEventListener("click", () => {
    setConvertMode(button.dataset.convertMode);
    if (convertMode === "batch" && batchInput) batchInput.focus();
    else convertInput.focus();
  });
});

$$("[data-batch-format]").forEach((button) => {
  button.addEventListener("click", () => {
    batchFormat = button.dataset.batchFormat || "auto";
    $$("[data-batch-format]").forEach((item) => {
      item.setAttribute("aria-pressed", item.dataset.batchFormat === batchFormat ? "true" : "false");
    });
    updateBatchConversion();
  });
});

if (batchInput) {
  batchInput.addEventListener("input", updateBatchConversion);
}
if (batchCopy) {
  batchCopy.addEventListener("click", () => copyFrom(batchCopy, batchResult.textContent));
}
if (batchClear) {
  batchClear.addEventListener("click", () => {
    batchInput.value = "";
    updateBatchConversion();
    batchInput.focus();
  });
}
if (batchSample) {
  batchSample.addEventListener("click", () => {
    batchInput.value = [
      "github.com/cli/cli/releases/download/v2.62.0/gh_2.62.0_linux_amd64.tar.gz",
      "git clone -b main github.com/cli/cli",
      "huggingface.co/bert-base-uncased/resolve/main/config.json",
      "ghcr.io/home-assistant/home-assistant:stable",
      "pip install requests",
    ].join("\n");
    updateBatchConversion();
    batchInput.focus();
  });
}

const copyConversion = async () => {
  if (convertCopy.disabled) return;
  const ok = await copyFrom(convertCopy, convertResult.textContent);
  if (ok && convertInput.value.trim()) {
    rememberRecent(convertInput.value);
  }
};

convertInput.addEventListener("input", () => {
  $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
  updateConversion(true);
});

convertInput.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !convertCopy.disabled) {
    event.preventDefault();
    copyConversion();
  } else if (event.key === "Escape" && convertInput.value) {
    event.preventDefault();
    convertInput.value = "";
    $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
    updateConversion(true);
  }
});

convertClear.addEventListener("click", () => {
  convertInput.value = "";
  $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
  updateConversion(true);
  convertInput.focus();
});

if (convertPaste) {
  convertPaste.addEventListener("click", async () => {
    try {
      const text = await navigator.clipboard.readText();
      if (!text.trim()) {
        toast(pick("剪贴板是空的", "Clipboard is empty"));
        return;
      }
      const lines = text.trim().split(/\r?\n/).filter((l) => l.trim());
      if (lines.length > 1 && batchInput) {
        batchInput.value = lines.join("\n");
        setConvertMode("batch");
        batchInput.focus();
        return;
      }
      convertInput.value = text.trim();
      $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
      updateConversion(true);
      convertInput.focus();
    } catch (_error) {
      toast(pick("浏览器拒绝了剪贴板读取，请手动粘贴", "Browser denied clipboard read; please paste manually"));
    }
  });
}

const samples = {
  github: "github.com/cli/cli/releases/download/v2.62.0/gh_2.62.0_linux_amd64.tar.gz",
  repo: "github.com/cli/cli",
  script: "raw.githubusercontent.com/nvm-sh/nvm/v0.40.1/install.sh",
  huggingface: "huggingface.co/bert-base-uncased/resolve/main/config.json",
  docker: "nginx:latest",
  npm: "npm install express",
  pypi: "pip install requests",
  goproxy: "go get github.com/gin-gonic/gin@latest",
  cargo: "crates.io/crates/serde",
};

$$("[data-sample]").forEach((button) => {
  button.addEventListener("click", () => {
    convertInput.value = samples[button.dataset.sample] || "";
    $$("[data-sample]").forEach((item) => {
      item.setAttribute("aria-pressed", item === button ? "true" : "false");
    });
    updateConversion(true);
    convertInput.focus();
  });
});

convertCopy.addEventListener("click", copyConversion);

renderRecent();

/* ---------- Offline pack ---------- */

const maxImages = 16;
const imageArea = $("#images");
const packCount = $("#pack-count");
const navPackBadge = $("#nav-pack-badge");
const packError = $("#pack-error");
const packClear = $("#pack-clear");
const packList = $("#pack-list");
const packSummary = $("#pack-summary");
const download = $("#download");
const platformSelect = $("#platform");
const platformCustomField = $("#platform-custom-field");
const platformCustomInput = $("#platform-custom");
const compressedToggle = $("#compressed-layers");

let brokenDetails = new Map(); // ref -> { code, status, availablePlatforms }
const tagSizeMap = new Map(); // normalized "repo:tag" -> bytes
let packErrorState = null; // { kind: "empty"|"over"|"dup"|"invalid"|"platform", extra }
let downloadState = { kind: "none" };

const imageLines = () => imageArea.value.split(/\r?\n/).map((item) => item.trim()).filter(Boolean);
const invalidImages = (lines) => lines.filter((line) => !imagePattern.test(line.toLowerCase()));

const canonicalRefKey = (ref) => {
  let clean = String(ref || "").trim().toLowerCase().replace(/^docker\.io\//, "");
  if (clean.startsWith("library/") && clean.split("/").length === 2) {
    clean = clean.slice("library/".length);
  }
  return clean;
};

const selectedPlatform = () => {
  if (platformSelect.value === "custom") {
    return (platformCustomInput && platformCustomInput.value.trim()) || "";
  }
  return platformSelect.value;
};

const platformValid = (value) => !value || /^[a-z0-9]+(?:[._-][a-z0-9]+)*\/[a-z0-9]+(?:[._-][a-z0-9]+)*(?:\/[a-z0-9]+(?:[._-][a-z0-9]+)*)?$/i.test(value);

const offlineCommand = (lines) => {
  const params = new URLSearchParams();
  (lines.length ? lines : ["alpine:latest"]).forEach((line) => params.append("image", line));
  const plat = selectedPlatform();
  if (plat) params.set("platform", plat);
  if (!compressedToggle.checked) params.set("compressed_layers", "false");
  return `curl -fL -o images.tar "${origin}/api/offline?${params.toString()}"\ndocker load -i images.tar`;
};

const syncTagPressed = () => {
  const image = tagState.image;
  const lines = imageLines();
  $$("#tag-results .tag-chip").forEach((chip) => {
    chip.setAttribute("aria-pressed", lines.includes(`${image}:${chip.dataset.tag}`) ? "true" : "false");
  });
};

const formatSize = (bytes) => {
  const value = Number(bytes) || 0;
  if (value >= 1 << 30) return `${(value / (1 << 30)).toFixed(1)} GB`;
  if (value >= 1 << 20) return `${(value / (1 << 20)).toFixed(1)} MB`;
  return value ? `${Math.max(1, Math.round(value / 1024))} KB` : "";
};

const duplicateSetFor = (lines) => {
  const counts = new Map();
  lines.forEach((line) => counts.set(line, (counts.get(line) || 0) + 1));
  const dups = new Set();
  counts.forEach((count, key) => {
    if (count > 1) dups.add(key);
  });
  return dups;
};

const renderPackSummary = (lines, dups) => {
  if (!packSummary) return;
  if (!lines.length) {
    packSummary.hidden = true;
    packSummary.replaceChildren();
    return;
  }
  const unique = Array.from(new Set(lines));
  let knownCount = 0;
  let totalBytes = 0;
  unique.forEach((ref) => {
    const size = tagSizeMap.get(canonicalRefKey(ref));
    if (size > 0) {
      knownCount += 1;
      totalBytes += size;
    }
  });
  const nodes = [];
  const summaryParts = [];
  if (knownCount > 0) {
    const sizeText = formatSize(totalBytes);
    summaryParts.push(pick(
      `预估压缩体积 ≈ ${sizeText}（基于 ${knownCount}/${unique.length} 个已知标签体积，实际视架构与压缩选项略有差异）`,
      `Est. compressed size ≈ ${sizeText} (from ${knownCount}/${unique.length} known tags; actual varies by platform & compression)`
    ));
  }
  if (dups.size > 0) {
    summaryParts.push(pick(`检测到 ${dups.size} 项重复引用`, `${dups.size} duplicate reference(s) detected`));
  }
  if (!summaryParts.length) {
    packSummary.hidden = true;
    packSummary.replaceChildren();
    return;
  }
  nodes.push(create("p", "pack-summary__text", summaryParts.join(pick("；", "; "))));
  if (dups.size > 0) {
    const dedupBtn = create("button", "ui-btn ui-btn--secondary ui-btn--sm", pick("一键去重", "Deduplicate"));
    dedupBtn.type = "button";
    dedupBtn.addEventListener("click", () => {
      writeImageLines(Array.from(new Set(imageLines())));
      toast(pick("已移除重复的镜像引用", "Removed duplicate image references"));
    });
    nodes.push(dedupBtn);
  }
  packSummary.replaceChildren(...nodes);
  packSummary.hidden = false;
};

const shortCodeTag = (detail) => {
  if (!detail) return "";
  switch (String(detail.code || "").toUpperCase()) {
    case "IMAGE_NOT_FOUND": return pick("不存在", "Not found");
    case "AUTH_REQUIRED": return pick("需鉴权", "Auth required");
    case "UPSTREAM_RATE_LIMITED": return pick("限流", "Rate limited");
    case "PLATFORM_UNSUPPORTED": return pick("架构不匹配", "Arch mismatch");
    case "REGISTRY_UNSUPPORTED": return pick("不支持仓库", "Unsupported");
    default: return pick("解析失败", "Failed");
  }
};

const renderPackList = () => {
  if (!packList) return;
  const lines = imageLines();
  const dups = duplicateSetFor(lines);
  renderPackSummary(lines, dups);
  if (!lines.length) {
    packList.replaceChildren(create("p", "pack-list__hint", pick("还没有加入镜像：点选标签页里的标签，或在上方直接填写镜像引用。", "No images added yet: select tags on the left or enter image references above.")));
    return;
  }
  packList.replaceChildren(...lines.map((line, idx) => {
    const brokenInfo = brokenDetails.get(line);
    const isBroken = Boolean(brokenInfo);
    const isDup = dups.has(line);
    const rowClass = isBroken ? "pack-item pack-item--broken" : isDup ? "pack-item pack-item--dup" : "pack-item";
    const row = create("div", rowClass);
    const remove = create("button", "pack-item__remove");
    remove.type = "button";
    remove.setAttribute("aria-label", pick(`移出 ${line}`, `Remove ${line}`));
    remove.title = pick(`移出 ${line}`, `Remove ${line}`);
    remove.innerHTML = '<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="m7 7 10 10M17 7 7 17" stroke="currentColor" stroke-width="2" stroke-linecap="round"/></svg>';
    remove.addEventListener("click", () => {
      brokenDetails.delete(line);
      const next = imageLines();
      next.splice(idx, 1);
      writeImageLines(next);
    });
    row.append(create("span", "pack-item__ref", line));
    if (isBroken) {
      row.append(create("span", "pack-item__reason", shortCodeTag(brokenInfo)));
    } else if (isDup) {
      row.append(create("span", "pack-item__reason", pick("重复", "Dup")));
    }
    row.append(remove);
    return row;
  }));
};

const renderQueue = () => {
  const lines = imageLines();
  packCount.textContent = `${lines.length} / ${maxImages}`;
  const over = lines.length > maxImages;
  packCount.dataset.state = over ? "over" : lines.length ? "filled" : "empty";
  packCount.className = "ui-badge ui-badge--plain" + (over ? " ui-badge--danger" : lines.length ? " ui-badge--info" : "");
  if (navPackBadge) {
    navPackBadge.textContent = String(lines.length);
    navPackBadge.hidden = lines.length === 0;
  }
  packClear.disabled = lines.length === 0;
  if (!packError.hidden && packError.dataset.source === "validate") {
    packError.hidden = true;
    packErrorState = null;
  }
  imageArea.removeAttribute("aria-invalid");
  examples["offline-cli"] = offlineCommand(lines);
  fill("offline-cli");
  store.set("pack", lines.join("\n"));
  syncTagPressed();
  renderPackList();
};

const writeImageLines = (lines) => {
  imageArea.value = lines.join("\n");
  renderQueue();
};

const revealPack = () => {
  showView("mirrors", true);
  $("#offline-heading").scrollIntoView({ behavior: "smooth", block: "start" });
};

const packIsVisible = () => {
  const box = $(".accel-pane-offline").getBoundingClientRect();
  return box.top < window.innerHeight && box.bottom > 80;
};

const addToPack = (reference) => {
  const lines = imageLines();
  if (lines.includes(reference)) return false;
  if (lines.length >= maxImages) return "full";
  writeImageLines([...lines, reference]);
  return true;
};

imageArea.value = store.get("pack") || "";
imageArea.addEventListener("input", () => {
  brokenDetails.clear();
  renderQueue();
});
imageArea.addEventListener("keydown", (event) => {
  if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
    event.preventDefault();
    offlineForm.requestSubmit();
  }
});
platformSelect.addEventListener("change", () => {
  if (platformCustomField) {
    platformCustomField.hidden = platformSelect.value !== "custom";
    if (!platformCustomField.hidden && platformCustomInput) {
      platformCustomInput.focus();
    }
  }
  brokenDetails.clear();
  renderQueue();
});
if (platformCustomInput) {
  platformCustomInput.addEventListener("input", () => {
    brokenDetails.clear();
    renderQueue();
  });
}
compressedToggle.addEventListener("change", renderQueue);
packClear.addEventListener("click", () => {
  const previous = imageArea.value;
  brokenDetails.clear();
  downloadState = { kind: "none" };
  writeImageLines([]);
  download.replaceChildren();
  toast(pick("离线包已清空", "Offline pack cleared"), {
    action: pick("撤销", "Undo"),
    onAction: () => {
      imageArea.value = previous;
      renderQueue();
    },
  });
});

convertAdd.addEventListener("click", () => {
  if (!currentConversion || currentConversion.kind !== "image") return;
  const added = addToPack(currentConversion.ref);
  if (added === "full") {
    toast(pick(`离线包最多 ${maxImages} 个镜像`, `Offline pack supports up to ${maxImages} images`), { action: pick("查看", "View"), onAction: revealPack });
    return;
  }
  toast(added
    ? pick(`已加入离线包，共 ${imageLines().length} 个`, `Added to offline pack (${imageLines().length} total)`)
    : pick("离线包里已经有这个镜像", "Image is already in the offline pack"),
  { action: pick("查看", "View"), onAction: revealPack });
});

/* ---------- Search ---------- */

const searchForm = $("#search-form");
const searchButton = searchForm.querySelector("button");
const queryInput = $("#query");
const results = $("#results");
const resultsMeta = $("#results-meta");
const resultsMore = $("#results-more");
const searchState = {
  query: "",
  page: 1,
  controller: null,
  selected: "",
  entries: [],
  count: 0,
  status: "idle", // "idle"|"results"|"empty"|"error"
  errorMessage: "",
  errorStatus: 0,
  errorCode: "",
};

const compactNumber = (value) => {
  const number = Number(value) || 0;
  if (isEn()) {
    if (number >= 1e9) return `${(number / 1e9).toFixed(1).replace(/\.0$/, "")}B`;
    if (number >= 1e6) return `${(number / 1e6).toFixed(1).replace(/\.0$/, "")}M`;
    if (number >= 1e3) return `${(number / 1e3).toFixed(1).replace(/\.0$/, "")}K`;
    return String(number);
  }
  if (number >= 1e8) return `${(number / 1e8).toFixed(number >= 1e9 ? 0 : 1).replace(/\.0$/, "")} 亿`;
  if (number >= 1e4) return `${(number / 1e4).toFixed(number >= 1e5 ? 0 : 1).replace(/\.0$/, "")} 万`;
  return String(number);
};

const repositoryName = (value) => value.trim().toLowerCase().replace(/^docker\.io\//, "").replace(/@.*$/, "").replace(/:[^/]*$/, "");

const renderResultCard = (entry) => {
  const name = entry.repo_name || entry.name;
  const card = create("button", "result-card");
  card.type = "button";
  card.dataset.name = name;
  card.setAttribute("aria-pressed", searchState.selected === name ? "true" : "false");
  const title = create("span", "result-title");
  title.append(create("strong", "", name));
  if (entry.is_official) {
    title.append(create("span", "ui-badge ui-badge--info ui-badge--plain", pick("官方", "Official")));
  }
  const detail = create("span", "result-desc", entry.short_description || pick("暂无简介", "No description"));
  const meta = create("span", "result-meta");
  meta.append(create("span", "", `★ ${compactNumber(entry.star_count)}`), create("span", "", pick(`${compactNumber(entry.pull_count)} 次拉取`, `${compactNumber(entry.pull_count)} pulls`)));
  card.append(title, detail, meta);
  card.addEventListener("click", () => {
    searchState.selected = name;
    $$("#results .result-card").forEach((item) => item.setAttribute("aria-pressed", item === card ? "true" : "false"));
    $("#tag-image").value = name;
    loadTags(false);
    const tags = $(".accel-pane-tags");
    if (tags.getBoundingClientRect().top > window.innerHeight * 0.6) {
      tags.scrollIntoView({ behavior: "smooth", block: "start" });
    }
  });
  return card;
};

const renderSearchArea = () => {
  if (searchState.status === "results") {
    results.replaceChildren(...searchState.entries.map(renderResultCard));
    resultsMeta.textContent = searchState.count ? pick(`${compactNumber(searchState.count)} 个结果`, `${compactNumber(searchState.count)} results`) : "";
  } else if (searchState.status === "empty") {
    resultsMeta.textContent = "";
    renderEmpty(
      results,
      pick("没有找到匹配的镜像", "No matching images"),
      pick(`没有与「${searchState.query}」匹配的仓库，换一个关键字再试。`, `No repositories matched "${searchState.query}". Try another keyword.`)
    );
  } else if (searchState.status === "error") {
    resultsMeta.textContent = "";
    renderError(
      results,
      pick("搜索失败", "Search failed"),
      friendlyError(searchState.errorMessage, searchState.errorStatus, searchState.errorCode),
      [{ label: pick("重试", "Retry"), onClick: () => runSearch(false) }]
    );
  }
};

const runSearch = async (append) => {
  const query = append ? searchState.query : repositoryName(queryInput.value) || queryInput.value.trim();
  if (!query) {
    queryInput.focus();
    return;
  }
  if (searchState.controller) searchState.controller.abort();
  const controller = new AbortController();
  searchState.controller = controller;
  searchState.query = query;
  searchState.page = append ? searchState.page + 1 : 1;
  setBusy(append ? resultsMore : searchButton, true, append ? pick("正在加载…", "Loading...") : pick("搜索中", "Searching..."));
  if (!append) {
    searchState.entries = [];
    searchState.count = 0;
    resultsMore.hidden = true;
    resultsMeta.textContent = "";
    results.setAttribute("aria-busy", "true");
    renderLoading(results, pick("正在搜索 Docker Hub…", "Searching Docker Hub..."));
  }
  try {
    const payload = await api(`/api/search?q=${encodeURIComponent(query)}&page=${searchState.page}&page_size=10`, { signal: controller.signal });
    const entries = Array.isArray(payload.results) ? payload.results : [];
    if (!append && entries.length === 0) {
      searchState.status = "empty";
      renderSearchArea();
      announce(pick("没有找到匹配的镜像", "No matching images"));
      return;
    }
    searchState.entries = append ? searchState.entries.concat(entries) : entries;
    searchState.count = Number(payload.count) || searchState.entries.length;
    searchState.status = "results";
    renderSearchArea();
    resultsMore.hidden = !payload.next;
    announce(pick(`已加载 ${searchState.entries.length} 个搜索结果`, `Loaded ${searchState.entries.length} search results`));
  } catch (error) {
    if (error.name === "AbortError") return;
    if (append) {
      searchState.page -= 1;
      toast(error.message);
    } else {
      searchState.status = "error";
      searchState.errorMessage = error.rawMessage || error.message;
      searchState.errorStatus = error.status || 0;
      searchState.errorCode = error.code || "";
      renderSearchArea();
    }
  } finally {
    if (searchState.controller === controller) {
      results.removeAttribute("aria-busy");
      setBusy(append ? resultsMore : searchButton, false);
    }
  }
};

searchForm.addEventListener("submit", (event) => {
  event.preventDefault();
  runSearch(false);
});
resultsMore.addEventListener("click", () => runSearch(true));

$$("[data-quick-search]").forEach((button) => {
  button.addEventListener("click", () => {
    queryInput.value = button.dataset.quickSearch || "";
    runSearch(false);
  });
});

/* ---------- Tags ---------- */

const tagForm = $("#tags-form");
const tagButton = tagForm.querySelector("button");
const tagImage = $("#tag-image");
const tagBoard = $("#tag-results");
const tagTools = $("#tag-tools");
const tagFilter = $("#tag-filter");
const tagMeta = $("#tag-meta");
const tagsMore = $("#tags-more");
const tagState = {
  image: "",
  page: 1,
  items: [],
  count: 0,
  arch: "",
  controller: null,
  status: "idle", // "idle"|"loaded"|"error"
  errorMessage: "",
  errorStatus: 0,
  errorCode: "",
};

const tagArches = (entry) => Array.from(new Set(
  (entry.images || [])
    .map((image) => [image.architecture, image.variant].filter(Boolean).join("/"))
    .filter((arch) => arch && arch !== "unknown"),
));

const tagMatchesArch = (entry, arch) => {
  if (!arch) return true;
  const wanted = arch.toLowerCase();
  return (entry.images || []).some((image) => {
    const base = String(image.architecture || "").toLowerCase();
    const full = [base, String(image.variant || "").toLowerCase()].filter(Boolean).join("/");
    return full === wanted || base === wanted;
  });
};

const tagTooltip = (entry) => {
  const parts = [];
  if (entry.last_updated) {
    parts.push(pick(`更新于 ${entry.last_updated.slice(0, 10)}`, `Updated ${entry.last_updated.slice(0, 10)}`));
  }
  if (entry.full_size) parts.push(formatSize(entry.full_size));
  const arches = tagArches(entry);
  if (arches.length) parts.push(arches.join(", "));
  return parts.join(" · ");
};

const renderTags = () => {
  if (tagState.status === "error") {
    renderError(
      tagBoard,
      pick("标签加载失败", "Failed to load tags"),
      friendlyError(tagState.errorMessage, tagState.errorStatus, tagState.errorCode),
      [{ label: pick("重试", "Retry"), onClick: () => loadTags(false) }]
    );
    return;
  }
  if (tagState.status !== "loaded") return;
  const term = tagFilter.value.trim().toLowerCase();
  const arch = tagState.arch;
  const visible = tagState.items.filter((entry) => {
    if (term && !entry.name.toLowerCase().includes(term)) return false;
    if (arch && !tagMatchesArch(entry, arch)) return false;
    return true;
  });
  if (visible.length === 0) {
    const desc = term || arch
      ? pick("当前筛选条件下没有匹配的已加载标签。", "No loaded tags match the current filter.")
      : pick("该镜像没有可显示的标签。", "No tags available for this image.");
    const actions = term || arch
      ? [{
        label: pick("清除筛选", "Clear filter"),
        onClick: () => {
          tagFilter.value = "";
          setTagArch("");
        },
      }]
      : [];
    renderEmpty(tagBoard, term || arch ? pick("没有匹配的标签", "No matching tags") : pick("没有可显示的标签", "No tags available"), desc, actions);
    return;
  }
  tagBoard.replaceChildren(...visible.map((entry) => {
    const chip = create("button", "tag-chip");
    chip.type = "button";
    chip.dataset.tag = entry.name;
    chip.title = tagTooltip(entry);
    const check = create("span", "tag-chip__check");
    check.setAttribute("aria-hidden", "true");
    check.innerHTML = '<svg viewBox="0 0 24 24" fill="none"><path d="m5 12.5 4.5 4.5L19 7.5" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/></svg>';
    chip.append(check, create("span", "tag-chip__name", entry.name));
    const size = formatSize(entry.full_size);
    if (size) chip.append(create("span", "tag-chip__size", size));
    chip.addEventListener("click", () => {
      const reference = `${tagState.image}:${entry.name}`;
      const lines = imageLines();
      if (lines.includes(reference)) {
        brokenDetails.delete(reference);
        writeImageLines(lines.filter((item) => item !== reference));
        toast(pick(`已移出 ${reference}`, `Removed ${reference}`));
        return;
      }
      if (lines.length >= maxImages) {
        toast(pick(`离线包最多 ${maxImages} 个镜像`, `Offline pack supports up to ${maxImages} images`));
        return;
      }
      writeImageLines([...lines, reference]);
      if (packIsVisible()) {
        toast(pick(`已加入 ${reference}`, `Added ${reference}`));
      } else {
        toast(pick(`已加入离线包，共 ${imageLines().length} 个`, `Added to offline pack (${imageLines().length} total)`), { action: pick("查看", "View"), onAction: revealPack });
      }
    });
    return chip;
  }));
  syncTagPressed();
};

const setTagArch = (arch) => {
  tagState.arch = arch;
  $$("#tag-arch-filter [data-arch]").forEach((button) => {
    button.setAttribute("aria-pressed", button.dataset.arch === arch ? "true" : "false");
  });
  renderTags();
};

$$("#tag-arch-filter [data-arch]").forEach((button) => {
  button.addEventListener("click", () => setTagArch(button.dataset.arch || ""));
});

const loadTags = async (append) => {
  const image = append ? tagState.image : repositoryName(tagImage.value);
  if (!image) {
    tagImage.focus();
    return;
  }
  if (!append) tagImage.value = image;
  if (tagState.controller) tagState.controller.abort();
  const controller = new AbortController();
  tagState.controller = controller;
  tagState.page = append ? tagState.page + 1 : 1;
  setBusy(append ? tagsMore : tagButton, true, append ? pick("正在加载…", "Loading...") : pick("加载中", "Loading"));
  if (!append) {
    tagState.image = image;
    tagState.items = [];
    tagState.arch = "";
    tagState.status = "idle";
    $$("#tag-arch-filter [data-arch]").forEach((button) => {
      button.setAttribute("aria-pressed", button.dataset.arch === "" ? "true" : "false");
    });
    tagFilter.value = "";
    tagTools.hidden = true;
    tagsMore.hidden = true;
    tagMeta.textContent = "";
    tagBoard.setAttribute("aria-busy", "true");
    renderLoading(tagBoard, pick("正在加载标签…", "Loading tags..."), 6, "chip");
  }
  try {
    const payload = await api(`/api/tags?image=${encodeURIComponent(image)}&page=${tagState.page}&page_size=100`, { signal: controller.signal });
    const entries = Array.isArray(payload.results) ? payload.results : [];
    entries.forEach((entry) => {
      if (entry && entry.name && entry.full_size > 0) {
        tagSizeMap.set(canonicalRefKey(`${image}:${entry.name}`), Number(entry.full_size));
      }
    });
    tagState.items = append ? tagState.items.concat(entries) : entries;
    tagState.count = Number(payload.count) || tagState.items.length;
    tagState.status = "loaded";
    tagMeta.textContent = tagState.items.length ? pick(`${image} · ${tagState.count} 个标签`, `${image} · ${tagState.count} tags`) : image;
    tagTools.hidden = tagState.items.length === 0;
    tagsMore.hidden = !payload.next;
    renderTags();
    renderPackList();
    announce(pick(`已加载 ${tagState.items.length} 个标签`, `Loaded ${tagState.items.length} tags`));
  } catch (error) {
    if (error.name === "AbortError") return;
    if (append) {
      tagState.page -= 1;
      toast(error.message);
    } else {
      tagState.status = "error";
      tagState.errorMessage = error.rawMessage || error.message;
      tagState.errorStatus = error.status || 0;
      tagState.errorCode = error.code || "";
      renderTags();
    }
  } finally {
    if (tagState.controller === controller) {
      tagBoard.removeAttribute("aria-busy");
      setBusy(append ? tagsMore : tagButton, false);
    }
  }
};

tagForm.addEventListener("submit", (event) => {
  event.preventDefault();
  searchState.selected = repositoryName(tagImage.value);
  $$("#results .result-card").forEach((item) => item.setAttribute("aria-pressed", item.dataset.name === searchState.selected ? "true" : "false"));
  loadTags(false);
});
tagsMore.addEventListener("click", () => loadTags(true));
tagFilter.addEventListener("input", renderTags);
tagFilter.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && tagFilter.value) {
    event.preventDefault();
    tagFilter.value = "";
    renderTags();
  }
});

/* ---------- Prepare download ---------- */

const offlineForm = $("#offline-form");
const packSubmit = $("#pack-submit");
let countdown = 0;

const formatPackErrorState = (state) => {
  if (!state) return "";
  switch (state.kind) {
    case "empty":
      return pick("请至少填写一个镜像引用，或在标签列表中点选。", "Enter at least one image reference, or select from the tag list.");
    case "over":
      return pick(`一次最多打包 ${maxImages} 个镜像，当前 ${state.count} 个。`, `Up to ${maxImages} images per pack (currently ${state.count}).`);
    case "dup":
      return pick(`重复的镜像引用：${state.items.join("、")}`, `Duplicate image references: ${state.items.join(", ")}`);
    case "invalid":
      return pick(
        `无法识别的镜像引用：${state.items.slice(0, 3).join("、")}${state.items.length > 3 ? " 等" : ""}`,
        `Unrecognized image references: ${state.items.slice(0, 3).join(", ")}${state.items.length > 3 ? ", etc." : ""}`
      );
    case "platform":
      return pick("自定义架构格式无效，请使用 os/arch 或 os/arch/variant（如 linux/arm64/v8）。", "Invalid custom platform format. Use os/arch or os/arch/variant (e.g. linux/arm64/v8).");
    default:
      return "";
  }
};

const showPackError = (state) => {
  packErrorState = state;
  packError.textContent = formatPackErrorState(state);
  packError.dataset.source = "validate";
  packError.hidden = false;
  imageArea.setAttribute("aria-invalid", "true");
  if (state.kind === "platform" && platformCustomInput) {
    platformCustomInput.focus();
  } else {
    imageArea.focus();
  }
};

const validatePack = (lines, platform) => {
  if (lines.length === 0) return { kind: "empty" };
  if (lines.length > maxImages) return { kind: "over", count: lines.length };
  const duplicates = Array.from(new Set(lines.filter((line, index) => lines.indexOf(line) !== index)));
  if (duplicates.length) return { kind: "dup", items: duplicates };
  const invalid = invalidImages(lines);
  if (invalid.length) return { kind: "invalid", items: invalid };
  if (!platformValid(platform)) return { kind: "platform" };
  return null;
};

const summaryText = (lines, platform, compressed) => pick(
  `${lines.length} 个镜像 · ${platform || "linux/amd64"} · ${compressed ? "压缩层" : "未压缩层"}`,
  `${lines.length} image${lines.length === 1 ? "" : "s"} · ${platform || "linux/amd64"} · ${compressed ? "compressed layers" : "uncompressed layers"}`
);

const renderReady = (payload, lines, platform, compressed, stateOverride = null) => {
  const deadline = (stateOverride && stateOverride.deadline) || Date.parse(payload.expires_at) || Date.now() + 5 * 60 * 1000;
  downloadState = {
    kind: "ready",
    payload,
    lines,
    platform,
    compressed,
    deadline,
    used: Boolean(stateOverride && stateOverride.used),
    expired: Boolean(stateOverride && stateOverride.expired),
  };

  const card = create("div", "ui-card ui-card--flat download-ready");
  const head = create("div", "ui-card__head download-head");
  const text = create("div");
  text.append(create("p", "ui-card__title", pick("离线包已就绪", "Offline pack ready")), create("p", "ui-card__desc", summaryText(lines, platform, compressed)));
  const badge = create("span", "ui-badge ui-badge--success", pick("可下载", "Ready"));
  head.append(text, badge);

  const actions = create("div", "download-actions");
  const link = create("a", "ui-btn download-link");
  link.href = payload.download_url;
  link.setAttribute("download", "images.tar");
  link.innerHTML = `<svg viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M12 4v11m0 0-4-4m4 4 4-4M5 18.5h14" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"/></svg><span>${pick("下载 images.tar", "Download images.tar")}</span>`;
  const regen = create("button", "ui-btn ui-btn--secondary", pick("重新生成", "Regenerate"));
  regen.type = "button";
  regen.hidden = true;
  regen.addEventListener("click", () => offlineForm.requestSubmit());
  actions.append(link, regen);

  const expiry = create("p", "ui-help-text download-expiry");
  const loadCommand = create("div", "snippet");
  const chrome = create("div", "snippet-chrome");
  chrome.append(create("p", "snippet-label", pick("下载后导入 Docker", "Import into Docker after download")), copyButton("docker load -i images.tar"));
  loadCommand.append(chrome, create("pre", "snippet-body", "docker load -i images.tar"));
  card.append(head, actions, expiry, loadCommand);
  download.replaceChildren(card);

  const expire = (message, labelText, isExpired) => {
    window.clearInterval(countdown);
    downloadState.used = !isExpired;
    downloadState.expired = Boolean(isExpired);
    link.removeAttribute("href");
    link.setAttribute("aria-disabled", "true");
    link.querySelector("span").textContent = labelText || pick("链接已使用", "Link used");
    badge.className = "ui-badge ui-badge--plain";
    badge.textContent = isExpired ? pick("已过期", "Expired") : pick("已开始下载", "Downloading");
    card.dataset.state = "used";
    regen.hidden = false;
    expiry.textContent = message;
  };
  const tick = () => {
    const left = Math.max(0, Math.round((deadline - Date.now()) / 1000));
    if (left === 0) {
      expire(pick("链接已过期，点击右侧重新生成。", "Link expired. Click Regenerate to create a new one."), pick("链接已过期", "Link expired"), true);
      return;
    }
    const timeText = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    expiry.textContent = pick(`${timeText} 后失效 · 链接只能下载一次`, `Expires in ${timeText} · Single-use download link`);
  };
  window.clearInterval(countdown);
  if (downloadState.used) {
    expire(pick("下载已开始。如需再次下载，可重新生成离线包。", "Download started. Regenerate to download again."), pick("链接已使用", "Link used"), false);
  } else if (downloadState.expired) {
    expire(pick("链接已过期，点击右侧重新生成。", "Link expired. Click Regenerate to create a new one."), pick("链接已过期", "Link expired"), true);
  } else {
    tick();
    countdown = window.setInterval(tick, 1000);
  }
  link.addEventListener("click", () => {
    window.setTimeout(() => expire(pick("下载已开始。如需再次下载，可重新生成离线包。", "Download started. Regenerate to download again."), pick("链接已使用", "Link used"), false), 0);
  });
};

const renderDownloadError = () => {
  if (downloadState.kind !== "error") return;
  const actions = [];
  const brokenEntries = downloadState.brokenEntries || [];
  if (brokenEntries.length) {
    actions.push({
      label: pick(`移出 ${brokenEntries.length} 个异常镜像`, `Remove ${brokenEntries.length} failed image(s)`),
      primary: true,
      onClick: () => {
        const failedSet = new Set(brokenEntries.map((item) => item.ref));
        const remaining = imageLines().filter((item) => !failedSet.has(item));
        brokenDetails.clear();
        downloadState = { kind: "none" };
        writeImageLines(remaining);
        download.replaceChildren();
        toast(remaining.length
          ? pick(`已移出异常镜像，剩余 ${remaining.length} 个`, `Removed failed image(s), ${remaining.length} remaining`)
          : pick("已移出异常镜像", "Removed failed image(s)"));
      },
    });
  }
  actions.push({ label: pick("重试", "Retry"), onClick: () => offlineForm.requestSubmit() });

  let message;
  if (brokenEntries.length) {
    const details = brokenEntries.map((item) => {
      const reason = errorCodeReason(item.code, item.status, item.availablePlatforms) || pick("无法解析清单", "manifest resolution failed");
      return `${item.ref}（${reason}）`;
    });
    message = pick(
      `以下镜像生成失败：${details.join("；")}`,
      `Failed image(s): ${brokenEntries.map((item) => `${item.ref} (${errorCodeReason(item.code, item.status, item.availablePlatforms) || "manifest resolution failed"})`).join("; ")}`
    );
  } else {
    message = friendlyError(downloadState.rawMessage, downloadState.status, downloadState.code, downloadState.availablePlatforms);
  }
  renderError(download, pick("离线包生成失败", "Offline pack build failed"), message, actions);
};

const findBrokenImages = async (lines, platform) => {
  const broken = [];
  let cursor = 0;
  const worker = async () => {
    while (cursor < lines.length) {
      const line = lines[cursor];
      cursor += 1;
      const params = new URLSearchParams({ image: line });
      if (platform) params.set("platform", platform);
      try {
        await api(`/api/offline?${params.toString()}`, { method: "HEAD" });
      } catch (err) {
        broken.push({
          ref: line,
          code: err.code || "",
          status: err.status || 0,
          availablePlatforms: err.availablePlatforms || null,
        });
      }
    }
  };
  await Promise.all(Array.from({ length: Math.min(4, lines.length) }, worker));
  return lines.map((line) => broken.find((item) => item.ref === line)).filter(Boolean);
};

offlineForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const lines = imageLines();
  const platform = selectedPlatform();
  const problem = validatePack(lines, platform);
  if (problem) {
    showPackError(problem);
    return;
  }
  packError.hidden = true;
  packErrorState = null;
  brokenDetails.clear();
  renderPackList();
  window.clearInterval(countdown);
  const compressedLayers = compressedToggle.checked;
  setBusy(packSubmit, true, pick("正在生成…", "Building..."));
  renderLoading(download, pick(`正在解析 ${lines.length} 个镜像的清单…`, `Resolving manifests for ${lines.length} image(s)...`));
  let detectedBroken = [];
  try {
    const payload = await api("/api/offline/prepare", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        images: lines,
        platform,
        compressed_layers: compressedLayers,
      }),
    });
    try {
      await api(payload.download_url, { method: "HEAD" });
    } catch (error) {
      const broken = await findBrokenImages(lines, platform);
      if (broken.length) {
        detectedBroken = broken;
        throw error;
      }
      throw error;
    }
    renderReady(payload, lines, platform, compressedLayers);
    announce(pick("离线包已就绪，可以下载", "Offline pack is ready for download"));
  } catch (error) {
    if (detectedBroken.length) {
      brokenDetails = new Map(detectedBroken.map((item) => [item.ref, item]));
      renderPackList();
    }
    downloadState = {
      kind: "error",
      brokenEntries: detectedBroken,
      rawMessage: error.rawMessage || error.message,
      status: error.status || 0,
      code: error.code || "",
      availablePlatforms: error.availablePlatforms || null,
    };
    renderDownloadError();
    announce(pick("离线包生成失败", "Offline pack build failed"));
  } finally {
    setBusy(packSubmit, false);
  }
});

const bindImplicitI18nNodes = () => {
  const map = [
    ["#search-heading", "search_heading"],
    ["#tags-heading", "tags_heading"],
    ["#offline-heading", "offline_pack"],
    [".accel-cli-help > summary", "cli_help_summary"],
  ];
  map.forEach(([sel, key]) => {
    const node = $(sel);
    if (node) node.setAttribute("data-i18n", key);
  });
  if (i18n && typeof i18n.apply === "function") i18n.apply(document);
};

bindImplicitI18nNodes();

if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    if (srStatus) srStatus.textContent = "";
    const toastNode = $("#toast");
    if (toastNode) toastNode.hidden = true;
    $$("[data-copy], #copy-host, #convert-copy, #batch-copy").forEach((button) => {
      delete button.dataset.copyLabel;
    });
    $$("button[data-idle-label]").forEach((button) => {
      delete button.dataset.idleLabel;
    });
    examples["git-insteadof"] = `git config --global url."${origin}/github.com/".insteadOf "${httpsPrefix}github.com/"\n# ${pick("恢复默认", "Reset")}: git config --global --unset-all url."${origin}/github.com/".insteadOf`;
    fill("git-insteadof");
    if (dockerOtherRegistriesList) {
      const others = registryHosts.filter((item) => item !== "docker.io");
      dockerOtherRegistriesList.textContent = others.length ? others.join(pick("、", ", ")) : registryHosts.join(pick("、", ", "));
    }
    renderProbeResults();
    showDaemonTarget(currentDaemonOs);
    showHfShell(currentHfShell);
    showPackageManager(currentPm);
    showPyTool(currentPyTool);
    showGoShell(currentGoShell);
    renderRecent();
    updateConversion(false);
    renderPackList();
    if (packErrorState && !packError.hidden) {
      packError.textContent = formatPackErrorState(packErrorState);
    }
    renderSearchArea();
    if (tagState.status === "loaded" || tagState.status === "error") {
      if (tagState.items.length) {
        tagMeta.textContent = pick(`${tagState.image} · ${tagState.count} 个标签`, `${tagState.image} · ${tagState.count} tags`);
      }
      renderTags();
    }
    if (downloadState.kind === "ready") {
      renderReady(downloadState.payload, downloadState.lines, downloadState.platform, downloadState.compressed, downloadState);
    } else if (downloadState.kind === "error") {
      renderDownloadError();
    }
  });
}

renderEndpointStatus();
renderQueue();
loadSourcesManifest();
