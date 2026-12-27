const $ = (selector) => document.querySelector(selector);
const $$ = (selector) => Array.from(document.querySelectorAll(selector));
const i18n = window.NREUI && window.NREUI.i18n;
const isEn = () => Boolean(i18n && typeof i18n.isEn === "function" && i18n.isEn());
const pick = (zh, en) => (isEn() ? en : zh);

if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["资源加速", "Resource Accelerator"],
    tab_usage: ["转换", "Convert"],
    tab_mirrors: ["镜像", "Images"],
    theme_toggle: ["切换深浅色", "Toggle light/dark theme"],
    endpoint_aria: ["加速入口", "Accelerator endpoint"],
    supported_services: ["支持的服务", "Supported services"],
    probe_button: ["测速", "Test"],
    copy_endpoint: ["复制入口", "Copy endpoint"],
    paste_heading: ["粘贴链接、命令或镜像名", "Paste a link, command, or image reference"],
    convert_mode_aria: ["转换模式", "Conversion mode"],
    mode_single: ["单条", "Single"],
    mode_batch: ["批量", "Batch"],
    convert_input_label: ["原始链接或镜像名", "Original URL or image reference"],
    convert_placeholder: ["例如 github.com/cli/cli 或 nginx", "e.g. github.com/cli/cli or nginx"],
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
    sample_release: ["GitHub", "GitHub"],
    sample_docker: ["Docker", "Docker"],
    recent_aria: ["最近转换", "Recent conversions"],
    copy: ["复制", "Copy"],
    copy_all: ["复制全部", "Copy all"],
    offline_pack: ["离线包", "Offline Pack"],
    convert_kind_default: ["GitHub 文件", "GitHub File"],
    output_format: ["输出格式", "Output format"],
    open: ["打开", "Open"],
    add_offline: ["加入离线包", "Add to pack"],
    quick_ref_title: ["常用速查", "Quick Reference"],
    os_aria: ["操作系统", "Operating system"],
    docker_pull_label: ["直接拉取镜像", "Pull image directly"],
    docker_mirror_label: ["镜像源配置", "Mirror config"],
    docker_other_registries: ["其他容器仓库", "Other registries"],
    docker_other_registries_suffix: [" 在前缀后保留原域名，如 ", " keep their original host after the prefix, e.g. "],
    period: ["。", "."],
    github_file_label: ["下载发行包或文件", "Download release or file"],
    github_script_label: ["运行安装脚本", "Run install script"],
    github_clone_label: ["克隆仓库", "Clone repository"],
    git_insteadof_label: ["全局 Git 透明换源与恢复", "Global Git mirror & reset"],
    github_note: [
      "下载 .sh 与 .ps1 脚本时，内含的 GitHub、Hugging Face、npm、PyPI、Go 与 Cargo 直链会自动改写为当前域名；支持 Git LFS 对象下载。",
      "Direct GitHub, Hugging Face, npm, PyPI, Go, and Cargo URLs inside .sh and .ps1 scripts are automatically rewritten; Git LFS downloads are supported."
    ],
    shell_aria: ["命令行环境", "Shell environment"],
    hf_endpoint_label: ["hf / huggingface-cli 走加速", "Use mirror with hf / huggingface-cli"],
    hf_download_label: ["下载模型文件", "Download model file"],
    hf_clone_label: ["克隆模型仓库（Git LFS）", "Clone model repo (Git LFS)"],
    hf_note: [
      "设置 HF_ENDPOINT 指向 /huggingface.co 后，hf download、huggingface-cli、transformers 与 Git LFS 拉取均自动走当前域名。",
      "Point HF_ENDPOINT to /huggingface.co so hf download, huggingface-cli, transformers, and Git LFS all route through this domain."
    ],
    pm_aria: ["包管理器", "Package manager"],
    npm_registry_label: ["设置全局 registry", "Set global registry"],
    npm_once_label: ["单次临时加速安装", "One-off accelerated install"],
    npm_reset_label: ["恢复默认官方源", "Restore official registry"],
    npm_note: [
      "自动重写包元数据中的 dist.tarball 地址并完整保留 @scope%2fpkg 作用域包路径。",
      "Rewrites dist.tarball URLs in packuments and preserves scoped @scope%2fpkg paths."
    ],
    py_tool_aria: ["Python 工具", "Python tool"],
    pypi_global_label: ["设置全局镜像源", "Set global index URL"],
    pypi_once_label: ["单次临时加速安装", "One-off accelerated install"],
    pypi_reset_label: ["恢复默认官方源", "Restore official PyPI"],
    pypi_note: [
      "自动重写 /simple/ 索引内的 files.pythonhosted.org 包下载地址，元数据与包文件均走当前域名。",
      "Rewrites files.pythonhosted.org links inside /simple/ indexes so both metadata and wheels route through this domain."
    ],
    go_proxy_label: ["配置 GOPROXY 加速", "Configure GOPROXY mirror"],
    go_reset_label: ["恢复默认配置", "Restore default Go proxy"],
    go_note: [
      "同时代理 proxy.golang.org 与 sum.golang.org，保留 direct 回退以兼容私有模块。",
      "Proxies both proxy.golang.org and sum.golang.org while keeping direct fallback for private modules."
    ],
    cargo_config_label: ["写入配置文件", "Write config file"],
    cargo_note: [
      "自动改写 sparse index 的 config.json 下载基址指向当前域名的 static.crates.io 代理；移除该配置段即可恢复官方源。",
      "Rewrites sparse index config.json download base to this domain's static.crates.io proxy; remove the section to restore official crates.io."
    ],
    search_heading: ["Docker Hub 镜像", "Docker Hub images"],
    search_button: ["搜索", "Search"],
    quick_tags: ["常用仓库", "Popular"],
    back_search: ["返回搜索", "Back to search"],
    cancel_loading: ["取消加载", "Cancel"],
    cancel_pack: ["取消生成", "Cancel"],
    next_page: ["下一页", "Next"],
    prev_page: ["上一页", "Previous"],
    image_name: ["镜像名称", "Image name"],
    search_placeholder: ["搜索 Docker Hub，如 nginx", "Search Docker Hub, e.g. nginx"],
    tags_heading: ["标签", "Tags"],
    view_tags: ["查看标签", "List tags"],
    filter_tags_label: ["筛选标签", "Filter tags"],
    filter_tags_placeholder: ["筛选本页标签", "Filter tags on this page"],
    filter_arch_aria: ["按架构筛选", "Filter by architecture"],
    all: ["全部", "All"],
    images_label: ["镜像引用，每行一个", "Image references, one per line"],
    platform_label: ["架构", "Platform"],
    platform_default: ["默认 linux/amd64", "Default linux/amd64"],
    platform_custom: ["自定义平台…", "Custom platform..."],
    platform_custom_label: ["自定义目标平台", "Custom target platform"],
    platform_custom_placeholder: ["如 linux/arm64/v8 或 linux/s390x", "e.g. linux/arm64/v8 or linux/s390x"],
    keep_compressed: ["保留压缩层", "Keep compressed layers"],
    platform_help: ["指定平台时严格匹配。保留压缩层可减小文件。", "Explicit platforms must match. Compressed layers reduce file size."],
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
    if (button.dataset.copyLabel) label.textContent = button.dataset.copyLabel;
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
    case "TIMEOUT":
      return pick("等待超时，输入已保留，请重试。", "Timed out. Your input has been kept. Try again.");
    case "NETWORK_ERROR":
      return pick("网络连接中断，请重试。", "Connection lost. Try again.");
    case "INVALID_RESPONSE":
      return pick("服务返回了无效数据，请重试。", "Invalid response. Try again.");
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

const api = async (url, options = {}, timeout = 45000, clock = null) => {
  const controller = new AbortController();
  const abort = () => controller.abort();
  const timer = window.setTimeout(abort, timeout);
  options.signal?.addEventListener("abort", abort, { once: true });
  const failure = (code) => Object.assign(new Error(errorCodeReason(code)), { code });
  try {
    if (options.signal?.aborted) abort();
    const response = await fetch(url, { ...options, signal: controller.signal, mode: "same-origin", redirect: "error" });
    if (clock) {
      clock.received = performance.now();
      const serverTime = Date.parse(response.headers.get("Date") || "");
      clock.server = Number.isFinite(serverTime) ? serverTime : Date.now();
    }
    let payload = null;
    if (options.method !== "HEAD") {
      try {
        payload = await response.json();
      } catch (error) {
        if (controller.signal.aborted) throw error;
        if (response.ok) throw failure("INVALID_RESPONSE");
      }
    }
    if (controller.signal.aborted) throw new DOMException("Canceled", "AbortError");
    if (!response.ok) {
      const code = payload?.code || response.headers.get("X-Accelerator-Error-Code") || "";
      const availablePlatforms = payload?.available_platforms;
      const rawMessage = payload?.error || payload?.message || payload?.detail;
      throw Object.assign(new Error(friendlyError(rawMessage, response.status, code, availablePlatforms)), {
        status: response.status, code, rawMessage, availablePlatforms,
        issues: Array.isArray(payload?.issues) ? payload.issues : [],
      });
    }
    if (options.method !== "HEAD" && (!payload || typeof payload !== "object" || Array.isArray(payload))) throw failure("INVALID_RESPONSE");
    return payload || {};
  } catch (error) {
    if (options.signal?.aborted) throw new DOMException("Canceled", "AbortError");
    if (controller.signal.aborted) throw failure("TIMEOUT");
    if (error instanceof TypeError) throw failure("NETWORK_ERROR");
    throw error;
  } finally {
    window.clearTimeout(timer);
    options.signal?.removeEventListener("abort", abort);
  }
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

const renderState = (target, kind, title, message, actions = []) => {
  const box = create("div", kind);
  box.append(create("p", `${kind}__title`, title), create("p", `${kind}__desc`, message));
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

const endpointStatusLabel = $("#endpoint-status-label");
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
  endpointStatusLabel.hidden = probeState.status === "idle";
  if (endpointStatusLabel.hidden) return;
  endpointStatusLabel.dataset.status = probeState.status;
  if (probeState.status === "checking") {
    endpointStatusLabel.textContent = pick("正在检测连接…", "Testing…");
    return;
  }
  if (probeState.status === "error") {
    endpointStatusLabel.textContent = probeState.errorCode || probeState.errorStatus
      ? friendlyError(probeState.errorMessage, probeState.errorStatus, probeState.errorCode)
      : pick("测速暂不可用，仍可转换链接", "Upstream probe unavailable; link conversion still works");
    return;
  }
  const total = probeState.results.length;
  const okCount = probeState.results.filter((item) => item.ok).length;
  const cacheNote = probeState.cached ? pick("（缓存结果）", " (cached)") : "";
  if (okCount === total && total > 0) {
    endpointStatusLabel.textContent = pick(
      `${total} 项可达${cacheNote}`,
      `All ${total} reachable${cacheNote}`
    );
  } else {
    endpointStatusLabel.textContent = pick(
      `${okCount} / ${total} 项可达${cacheNote}`,
      `${okCount} / ${total} reachable${cacheNote}`
    );
  }
};

const probeBadgeClass = (item) => "accel-probe-chip" + (item.ok ? "" : " is-error");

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
  if (!probeState.results.length || probeState.status === "checking") {
    probeResults.hidden = true;
    probeResults.replaceChildren();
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

let probeController = null;
const runProbe = async () => {
  if (probeController) {
    probeController.abort();
    probeController = null;
    probeState.status = "idle";
    probeState.results = [];
    probeBtn.querySelector("span").textContent = pick("测速", "Test");
    renderProbeResults();
    return;
  }
  const controller = new AbortController();
  probeController = controller;
  probeState.status = "checking";
  probeState.errorCode = "";
  probeState.errorStatus = 0;
  probeState.errorMessage = "";
  renderProbeResults();
  probeBtn.querySelector("span").textContent = pick("取消", "Cancel");
  try {
    const payload = await api("/api/probe", { signal: controller.signal }, 20000);
    if (probeController !== controller) return;
    if (!Array.isArray(payload.results) || payload.results.some((item) => !item || typeof item.ok !== "boolean")) {
      throw Object.assign(new Error(errorCodeReason("INVALID_RESPONSE")), { code: "INVALID_RESPONSE" });
    }
    const list = payload.results;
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
    if (probeController !== controller) return;
    probeState.status = "error";
    probeState.results = [];
    probeState.errorCode = error.code || "";
    probeState.errorStatus = error.status || 0;
    probeState.errorMessage = error.rawMessage || error.message || "";
    renderProbeResults();
    announce(endpointStatusLabel.textContent);
  } finally {
    if (probeController === controller) {
      probeController = null;
      probeBtn.querySelector("span").textContent = pick("测速", "Test");
    }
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
    if (convertInput.value || batchInput.value) updateConversion(false);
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
  const pull = value.match(/^(?:sudo\s+)?(docker|podman|nerdctl)\s+(?:image\s+)?pull\s+(.+)$/i);
  if (pull) {
    const args = pull[2].trim().split(/\s+/);
    let platform = "";
    let image = "";
    for (let i = 0; i < args.length; i++) {
      const token = args[i];
      if (token === "--platform") platform = stripWrappingQuotes(args[++i] || "");
      else if (token.startsWith("--platform=")) platform = stripWrappingQuotes(token.slice(11));
      else if (!token.startsWith("-")) image = stripWrappingQuotes(token);
    }
    return { value: image, preferredFormat: "pull", runtime: pull[1].toLowerCase(), platform: platformValid(platform) ? platform : "" };
  }
  const clone = value.match(/^(?:git)\s+clone\s+(.+)$/i);
  if (clone) {
    const tokens = clone[1].trim().split(/\s+/);
    let candidate = "";
    const cloneFlags = [];
    for (let index = 0; index < tokens.length; index += 1) {
      const token = stripWrappingQuotes(tokens[index]);
      if (token === "--") {
        candidate = stripWrappingQuotes(tokens[index + 1] || "");
        break;
      }
      if (gitCloneValueFlags.has(token)) {
        const arg = stripWrappingQuotes(tokens[++index] || "");
        if ((token === "-b" || token === "--branch") && /^[\w][\w./-]*$/.test(arg)) cloneFlags.push(token, arg);
        if (token === "--depth" && /^[1-9]\d*$/.test(arg)) cloneFlags.push(token, arg);
        continue;
      }
      if (/^(--single-branch|--no-tags|--depth=[1-9]\d*|--branch=\w[\w./-]*)$/.test(token)) cloneFlags.push(token);
      if (token.startsWith("-")) {
        continue;
      }
      candidate = token;
      break;
    }
    return { value: candidate, preferredFormat: "clone", cloneFlags };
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
      return { npmCommand: { pm: npmCmd[1].toLowerCase(), pkgs: tokens.map(quote).join(" ") } };
    }
  }
  const pyCmd = value.match(/^(?:python3?\s+-m\s+)?(pip3?|uv\s+pip)\s+install\s+(.+)$/i);
  if (pyCmd) {
    const tokens = pyCmd[2].trim().split(/\s+/).map(stripWrappingQuotes).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => pyPkgPattern.test(token))) {
      return { pyCommand: { tool: pyCmd[1].toLowerCase().startsWith("uv") ? "uv" : "pip", pkgs: tokens.map(quote).join(" ") } };
    }
  }
  const goCmd = value.match(/^go\s+(get|install)\s+(.+)$/i);
  if (goCmd) {
    const tokens = goCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => /^[a-z0-9][a-z0-9._~+/@-]*$/i.test(token))) {
      return { goCommand: { action: goCmd[1].toLowerCase(), mod: tokens.join(" ") } };
    }
  }
  const cargoCmd = value.match(/^cargo\s+(add|install)\s+(.+)$/i);
  if (cargoCmd) {
    const tokens = cargoCmd[2].trim().split(/\s+/).filter((token) => !token.startsWith("-"));
    if (tokens.length && tokens.every((token) => cargoPkgPattern.test(token))) {
      return { cargoCommand: { action: cargoCmd[1].toLowerCase(), pkgs: tokens.map(quote).join(" ") } };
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
  if (!raw.trim()) return null;
  if (raw.length > 16384) return { kind: "invalid", message: pick("单行内容太长，请检查是否缺少换行。", "Line too long. Check your line breaks.") };
  const command = extractCommandTarget(raw);
  if (command.npmCommand) {
    const { pm, pkgs } = command.npmCommand;
    return {
      kind: "npm",
      label: pick("npm 包", "npm Package"),
      pkg: pkgs,
      pm,
      url: `${origin}/npm/`,
      notes: [],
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
      notes: [],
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
      notes: [],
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
  if (!target) return { kind: "invalid", message: pick("请输入完整地址。", "Enter a complete URL.") };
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
        pkg: quote(pkg),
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
        pkg: quote(cleanSegments[1]),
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
        pkg: quote(cleanSegments[1]),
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
      runtime: command.runtime || "docker",
      platform: command.platform || "",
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
  let hfType = "";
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
    const typed = segments.length === 3;
    hfType = typed ? (segments[0] === "datasets" ? "dataset" : "space") : "";
    label = hfType === "dataset" ? pick("Hugging Face 数据集", "Hugging Face Dataset") : hfType === "space" ? "Hugging Face Space" : pick("Hugging Face 模型", "Hugging Face Model");
    hfRepo = segments.slice(-2).join("/").replace(/\.git$/i, "");
    path = "/" + segments.join("/").replace(/\.git$/i, "") + ".git";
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
    hfType,
    cloneFlags: command.cloneFlags || [],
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
    const pull = `${result.runtime} pull${result.platform ? " --platform " + result.platform : ""} ${reference}`;
    if (format === "ref") return reference;
    if (format === "retag" && !result.ref.includes("@")) return `${pull} && ${result.runtime} tag ${reference} ${result.ref}`;
    return pull;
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
      const flag = result.hfType ? " --repo-type " + result.hfType : "";
      return `HF_ENDPOINT=${origin}/huggingface.co hf download${flag} ${quote(result.hfRepo)}`;
    }
    if (format === "clone") return ["git", "clone", ...result.cloneFlags, quote(result.url)].join(" ");
    return result.url;
  }
  if (format === "script") {
    return result.scriptExt === ".ps1"
      ? `irm '${result.url.replaceAll("'", "''")}' | iex`
      : `curl -fsSL ${quote(result.url)} | bash`;
  }
  if (format === "curl") return `curl -fLO ${quote(result.url)}`;
  if (format === "wget") return `wget ${quote(result.url)}`;
  if (format === "clone") return ["git", "clone", ...result.cloneFlags, quote(result.url)].join(" ");
  return result.url;
};

let currentConversion = null;

/* Recent conversions */
// Avoid writing signed download URLs or credentials from copied commands to storage.
const canRemember = (value) => typeof value === "string" && value.trim() && value.length <= 1024 &&
  !/[?#]|:\/\/[^/\s]*@|--?(?:header|user|password|token)\b|(?:auth|token|key|password)=/i.test(value);

const loadRecent = () => {
  try {
    const parsed = JSON.parse(store.get("recent") || "[]");
    return Array.isArray(parsed) ? parsed.filter(canRemember).slice(0, 4) : [];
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
  convertRecent.hidden = Boolean(convertInput.value);
};

const rememberRecent = (raw) => {
  const value = raw.trim();
  if (!canRemember(value)) return;
  recentItems = [value, ...recentItems.filter((item) => item !== value)].slice(0, 4);
  store.set("recent", JSON.stringify(recentItems));
  renderRecent();
};

const formatsForResult = (result) => getFormatsFor(result.kind).filter(([key]) => key !== "retag" || !result.ref.includes("@"));

const renderFormats = (result) => {
  const options = formatsForResult(result);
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

const updateConversion = (respectPreferred = true) => {
  if (convertMode === "batch") {
    updateBatchConversion();
    return;
  }
  cancelBatch();
  if (batchSnippet) batchSnippet.hidden = true;
  const raw = convertInput.value;
  convertClear.hidden = !raw;
  convertRecent.hidden = Boolean(raw) || !recentItems.length;
  const result = raw.trim() ? analyzeSource(raw) : null;
  currentConversion = result && result.kind !== "invalid" ? result : null;
  convertHint.hidden = !result || result.kind !== "invalid";
  if (result && result.kind === "invalid") {
    convertHint.textContent = result.message;
  }
  if (!currentConversion) {
    convertSnippet.hidden = true;
    convertIdle.hidden = Boolean(raw.trim());
    convertNote.hidden = true;
    convertCopy.disabled = true;
    convertResult.textContent = "";
    return;
  }
  const available = formatsForResult(currentConversion);
  if (respectPreferred && currentConversion.preferredFormat && available.some(([key]) => key === currentConversion.preferredFormat)) {
    chosenFormat[currentConversion.kind] = currentConversion.preferredFormat;
  }
  if (!available.some(([key]) => key === chosenFormat[currentConversion.kind]) && available.length) {
    chosenFormat[currentConversion.kind] = available[0][0];
  }
  const output = outputFor(currentConversion, chosenFormat[currentConversion.kind]);
  convertResult.textContent = output;
  convertKind.textContent = currentConversion.label;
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

let batchTimer = 0;
let skippedRanges = [];
let skippedIndex = 0;

const cancelBatch = () => {
  window.clearTimeout(batchTimer);
  batchTimer = 0;
};

const updateBatchConversion = () => {
  cancelBatch();
  convertSnippet.hidden = true;
  const value = batchInput.value;
  batchSnippet.hidden = !value.trim();
  batchClear.hidden = batchSnippet.hidden;
  batchSkippedBadge.hidden = true;
  batchSkippedNote.hidden = true;
  batchResult.textContent = "";
  batchCopy.disabled = true;
  skippedIndex = 0;
  skippedRanges = [];
  if (batchSnippet.hidden) return;
  if (value.length > 1024 * 1024) {
    batchSummary.textContent = pick("输入超过 1 MiB，请分批转换。", "More than 1 MiB of text. Split it into smaller batches.");
    return;
  }
  const output = [];
  let from = 0;
  let line = 0;
  // Keep source line offsets (including blank lines). Yield between
  // chunks so a new paste or a change of mode can interrupt a large job.
  const step = () => {
    const started = performance.now();
    do {
      line++;
      const newline = value.indexOf("\n", from);
      const end = newline < 0 ? value.length : newline;
      const raw = value.slice(from, end).trim();
      if (raw) {
        const parsed = analyzeSource(raw);
        if (!parsed || parsed.kind === "invalid") skippedRanges.push({ line, from, end });
        else output.push(batchLineOutput(parsed));
      }
      from = end + 1;
    } while (from < value.length && performance.now() - started < 7);
    if (from < value.length) {
      batchSummary.textContent = pick(`已处理 ${line} 行…`, `Processed ${line} lines…`);
      batchTimer = window.setTimeout(step, 0);
      return;
    }
    batchTimer = 0;
    batchSummary.textContent = pick(`已转换 ${output.length} 条`, `Converted ${output.length}`);
    if (skippedRanges.length) {
      batchSkippedBadge.textContent = pick(`定位未识别的 ${skippedRanges.length} 行`, `Find skipped lines (${skippedRanges.length})`);
      batchSkippedBadge.hidden = false;
      const numbers = skippedRanges.slice(0, 6).map((item) => item.line).join(", ") + (skippedRanges.length > 6 ? "…" : "");
      batchSkippedNote.textContent = pick(`已跳过第 ${numbers} 行，仅复制成功项。`, `Skipped lines ${numbers}. Only converted items are copied.`);
      batchSkippedNote.hidden = false;
    }
    batchResult.textContent = output.join("\n");
    batchCopy.disabled = output.length === 0;
  };
  step();
};

batchSkippedBadge.addEventListener("click", () => {
  if (!skippedRanges.length) return;
  const range = skippedRanges[skippedIndex++ % skippedRanges.length];
  batchInput.focus();
  batchInput.setSelectionRange(range.from, range.end);
  batchInput.scrollTop = Math.max(0, (range.line - 2) * parseFloat(getComputedStyle(batchInput).lineHeight));
});

batchInput.addEventListener("keydown", (event) => {
  if (!event.isComposing && (event.ctrlKey || event.metaKey) && event.key === "Enter" && !batchCopy.disabled) {
    event.preventDefault();
    batchCopy.click();
  }
});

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
  const value = convertInput.value;
  const ok = await copyFrom(convertCopy, convertResult.textContent);
  if (ok && value === convertInput.value && value.trim()) {
    rememberRecent(value);
  }
};

const pasteBatch = (value) => {
  if (!value.trim().includes("\n")) return false;
  batchInput.value = value.trim();
  setConvertMode("batch");
  batchInput.focus();
  return true;
};

convertInput.addEventListener("paste", (event) => {
  if (pasteBatch(event.clipboardData?.getData("text/plain") || "")) event.preventDefault();
});

convertInput.addEventListener("input", () => {
  $$("[data-sample]").forEach((item) => item.setAttribute("aria-pressed", "false"));
  updateConversion(true);
});

convertInput.addEventListener("keydown", (event) => {
  if (event.isComposing) return;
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
      if (pasteBatch(text)) return;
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
  docker: "nginx:latest",
  npm: "npm install express",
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
const packJump = $("#pack-jump");
const packEdit = $("#pack-edit");
const packInput = $("#pack-input");
const packCancel = $("#pack-cancel");
let editingPack = false;
let pendingPack = null;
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
  const raw = String(ref || "").trim().replace(/^docker\.io\//i, "");
  const tag = raw.lastIndexOf(":");
  const digest = raw.indexOf("@");
  const split = digest >= 0 ? digest : tag > raw.lastIndexOf("/") ? tag : -1;
  const repo = (split < 0 ? raw : raw.slice(0, split)).toLowerCase().replace(/^library\/([^/]+)$/, "$1");
  // Repository names normalize to lowercase but tags are case sensitive.
  return repo + (split < 0 ? ":latest" : raw.slice(split));
};

const uniqueImages = (lines) => {
  const keys = new Set();
  return lines.filter((line) => {
    const key = canonicalRefKey(line);
    if (keys.has(key)) return false;
    keys.add(key);
    return true;
  });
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
  if (plat) {
    params.set("platform", plat);
    params.set("strict_platform", "true");
  }
  if (!compressedToggle.checked) params.set("compressed_layers", "false");
  return `curl -fL -o images.tar "${origin}/api/offline?${params.toString()}"\ndocker load -i images.tar`;
};

const syncTagPressed = () => {
  const image = tagState.image;
  const keys = new Set(imageLines().map(canonicalRefKey));
  $$("#tag-results .tag-chip").forEach((chip) => {
    chip.setAttribute("aria-pressed", keys.has(canonicalRefKey(`${image}:${chip.dataset.tag}`)) ? "true" : "false");
  });
};

const formatSize = (bytes) => {
  const value = Number(bytes) || 0;
  if (value >= 1 << 30) return `${(value / (1 << 30)).toFixed(1)} GB`;
  if (value >= 1 << 20) return `${(value / (1 << 20)).toFixed(1)} MB`;
  return value ? `${Math.max(1, Math.round(value / 1024))} KB` : "";
};

const duplicateSetFor = (lines) => {
  const seen = new Set();
  const duplicates = new Set();
  for (const line of lines) {
    const key = canonicalRefKey(line);
    if (seen.has(key)) duplicates.add(key);
    seen.add(key);
  }
  return duplicates;
};

const renderPackSummary = (lines, dups) => {
  if (!packSummary) return;
  if (!lines.length) {
    packSummary.hidden = true;
    packSummary.replaceChildren();
    return;
  }
  const unique = uniqueImages(lines);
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
      `预估 ${sizeText}（已知 ${knownCount}/${unique.length} 个）`,
      `Est. ${sizeText} (${knownCount}/${unique.length} known)`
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
      writeImageLines(uniqueImages(imageLines()));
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
  const editing = editingPack || !lines.length || lines.length > maxImages;
  packInput.hidden = !editing;
  packList.hidden = editing;
  packEdit.hidden = !lines.length || lines.length > maxImages;
  packEdit.textContent = editing ? pick("完成", "Done") : pick("批量编辑", "Edit list");
  packEdit.setAttribute("aria-expanded", String(editing));
  packJump.hidden = !lines.length;
  packJump.textContent = pick(`离线包 (${lines.length})`, `Pack (${lines.length})`);
  if (editing) {
    packList.replaceChildren();
    return;
  }
  packList.replaceChildren(...lines.map((line, idx) => {
    const brokenInfo = brokenDetails.get(line);
    const isBroken = Boolean(brokenInfo);
    const isDup = dups.has(canonicalRefKey(line));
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
      const buttons = packList.querySelectorAll(".pack-item__remove");
      (buttons[Math.min(idx, buttons.length - 1)] || imageArea).focus();
      announce(pick(`已移出 ${line}`, `Removed ${line}`));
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

const invalidateDownload = () => {
  window.clearInterval(countdown);
  packSubmit.hidden = false;
  if (pendingPack) {
    const controller = pendingPack;
    pendingPack = null;
    controller.abort();
    packCancel.hidden = true;
  }
  downloadState = { kind: "none" };
  download.replaceChildren();
};

const renderQueue = () => {
  invalidateDownload();
  const lines = imageLines();
  packCount.textContent = `${lines.length} / ${maxImages}`;
  const over = lines.length > maxImages;
  packCount.dataset.state = over ? "over" : lines.length ? "filled" : "empty";
  packClear.hidden = lines.length === 0;
  if (!packError.hidden && packError.dataset.source === "validate") {
    packError.hidden = true;
    packErrorState = null;
  }
  imageArea.removeAttribute("aria-invalid");
  examples["offline-cli"] = lines.length <= maxImages ? offlineCommand(lines) : formatPackErrorState({ kind: "over", count: lines.length });
  fill("offline-cli");
  store.set("pack", lines.length <= maxImages && imageArea.value.length <= 65536 && !invalidImages(lines).length ? lines.join("\n") : "");
  syncTagPressed();
  renderPackList();
};

const writeImageLines = (lines) => {
  imageArea.value = lines.join("\n");
  editingPack = false;
  renderQueue();
};

const revealPack = () => {
  showView("mirrors", true);
  const heading = $("#offline-heading");
  heading.focus({ preventScroll: true });
  heading.scrollIntoView({ block: "start" });
};

const addToPack = (reference) => {
  const lines = imageLines();
  if (lines.some((line) => canonicalRefKey(line) === canonicalRefKey(reference))) return false;
  if (lines.length >= maxImages) return "full";
  writeImageLines([...lines, reference]);
  return true;
};

packJump.addEventListener("click", revealPack);
packEdit.addEventListener("click", () => {
  editingPack = !editingPack;
  renderPackList();
  if (editingPack) imageArea.focus();
});
packCancel.addEventListener("click", () => {
  invalidateDownload();
  packSubmit.focus();
});
imageArea.value = store.get("pack") || "";
imageArea.addEventListener("input", () => {
  editingPack = true;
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
const searchButton = $("#search-button");
const queryInput = $("#query");
const results = $("#results");
const resultsMeta = $("#results-meta");
const resultsMore = $("#results-more");
const searchState = {
  query: "",
  page: 1,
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
    title.append(create("span", "official", pick("官方", "Official")));
  }
  const detail = create("span", "result-desc", entry.short_description || pick("暂无简介", "No description"));
  const meta = create("span", "result-meta");
  meta.append(create("span", "", pick(`${compactNumber(entry.pull_count)} 次拉取`, `${compactNumber(entry.pull_count)} pulls`)));
  card.append(title, detail, meta);
  card.addEventListener("click", () => {
    searchState.selected = name;
    $$("#results .result-card").forEach((item) => item.setAttribute("aria-pressed", item === card ? "true" : "false"));
    loadTags(name);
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
      [{ label: pick("重试", "Retry"), onClick: runSearch }]
    );
  }
};

const tagButton = $("#direct-tags");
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
      [{ label: pick("重试", "Retry"), onClick: () => loadTags(tagState.image) }]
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
      ? pick("本页没有匹配项，可翻页或清除筛选。", "Try another page or clear the filters.")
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
      if (lines.some((line) => canonicalRefKey(line) === canonicalRefKey(reference))) {
        brokenDetails.delete(reference);
        writeImageLines(lines.filter((item) => canonicalRefKey(item) !== canonicalRefKey(reference)));
        announce(pick(`已移出 ${reference}`, `Removed ${reference}`));
        return;
      }
      if (lines.length >= maxImages) {
        toast(pick(`离线包最多 ${maxImages} 个镜像`, `Offline pack supports up to ${maxImages} images`));
        return;
      }
      writeImageLines([...lines, reference]);
      announce(pick(`已加入 ${reference}，共 ${lines.length + 1} 个`, `Added ${reference} (${lines.length + 1} total)`));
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

// Both actions share one input. Keep a short list of compact catalog
// pages for back/forward navigation without retaining full image metadata.
const catalogCache = new Map();
const tagPane = $(".accel-pane-tags");
const searchExamples = $("#search-examples");
const searchPages = $("#search-pages");
const tagPages = $("#tag-pages");
const searchPrev = $("#results-prev");
const tagPrev = $("#tags-prev");
const searchStop = $("#stop-load");
const tagStop = $("#stop-tags");
let pendingCatalog = null;

const catalogPage = async (url, tags, signal) => {
  const cached = catalogCache.get(url);
  if (cached && performance.now() < cached.expires) return cached;
  const data = await api(url, { signal });
  if (!Array.isArray(data.results)) {
    throw Object.assign(new Error(errorCodeReason("INVALID_RESPONSE")), { code: "INVALID_RESPONSE" });
  }
  const rows = [];
  const names = new Set();
  for (const item of data.results.slice(0, tags ? 36 : 10)) {
    const name = tags ? item?.name : item?.repo_name || item?.name;
    if (typeof name !== "string" || !name || name.length > 255 || names.has(name)) continue;
    names.add(name);
    if (tags) {
      if (!/^[\w][\w.-]{0,127}$/.test(name)) continue;
      const images = Array.isArray(item.images) ? item.images.slice(0, 48).map((image) => ({
        architecture: String(image?.architecture || "").slice(0, 32),
        variant: String(image?.variant || "").slice(0, 32),
      })) : [];
      rows.push({ name, images, full_size: Number(item.full_size), last_updated: String(item.last_updated || "").slice(0, 10) });
    } else {
      rows.push({ name, short_description: String(item.short_description || "").slice(0, 300),
        is_official: Boolean(item.is_official), pull_count: Number(item.pull_count), star_count: Number(item.star_count) });
    }
  }
  const page = { rows, count: Number(data.count) || rows.length, next: Boolean(data.next), expires: performance.now() + 30000 };
  if (!signal.aborted) {
    catalogCache.delete(url);
    if (catalogCache.size >= 8) catalogCache.delete(catalogCache.keys().next().value);
    catalogCache.set(url, page);
  }
  return page;
};

const updatePageControls = (tags) => {
  const state = tags ? tagState : searchState;
  const controls = tags ? tagPages : searchPages;
  (tags ? tagPrev : searchPrev).disabled = state.page <= 1;
  (tags ? tagsMore : resultsMore).disabled = !state.next;
  const lastPage = Math.max(state.page, Math.ceil(state.count / (tags ? 36 : 10)));
  controls.querySelector("span").textContent = state.page + " / " + lastPage;
  controls.hidden = (!state.next && state.page <= 1) || (!tags && !tagPane.hidden);
};

const finishCatalog = () => {
  if (!pendingCatalog) return;
  const { button, area, slowTimer } = pendingCatalog;
  clearTimeout(slowTimer);
  setBusy(button, false);
  area.removeAttribute("aria-busy");
  searchStop.hidden = true;
  tagStop.hidden = true;
  pendingCatalog = null;
};

const showCatalog = (tags) => {
  tagPane.hidden = !tags;
  results.hidden = tags;
  resultsMeta.hidden = tags;
  searchExamples.hidden = tags || searchState.status !== "idle";
  updatePageControls(false);
};

const stopCatalog = () => {
  if (!pendingCatalog) return;
  const { controller, tags } = pendingCatalog;
  controller.abort();
  finishCatalog();
  if (tags && tagState.status === "loading") {
    tagState.status = "idle";
    showCatalog(false);
  } else if (!tags && searchState.status === "loading") {
    searchState.status = "idle";
    results.replaceChildren();
    searchExamples.hidden = false;
  } else {
    updatePageControls(tags);
  }
};

const loadCatalog = async (tags, input, page = 1, navigation = false) => {
  const name = repositoryName(input) || input.trim();
  if (!name) {
    queryInput.focus();
    return;
  }
  const url = tags
    ? `/api/tags?image=${encodeURIComponent(name)}&page=${page}&page_size=36&view=compact`
    : `/api/search?q=${encodeURIComponent(name)}&page=${page}&page_size=10`;
  if (pendingCatalog?.url === url) return;
  stopCatalog();
  const button = tags ? tagButton : searchButton;
  const area = tags ? tagBoard : results;
  const controller = new AbortController();
  const state = tags ? tagState : searchState;
  const slowTimer = setTimeout(() => {
    if (pendingCatalog?.controller !== controller) return;
    const progress = area.querySelector(".ui-loading span:last-child");
    if (progress) progress.textContent = pick("仍在等待 Docker Hub…", "Waiting for Docker Hub…");
  }, 2500);
  pendingCatalog = { url, controller, tags, button, area, slowTimer };
  showCatalog(tags);
  (tags ? tagPages : searchPages).hidden = true;
  (tags ? tagStop : searchStop).hidden = false;
  area.setAttribute("aria-busy", "true");
  setBusy(button, true, pick("加载中…", "Loading…"));
  if (!navigation) {
    state.status = "loading";
    state.page = 1;
    state.next = false;
    state.count = 0;
    if (tags) {
      tagState.image = name;
      tagState.arch = "";
      tagState.items = [];
      tagFilter.value = "";
      tagTools.hidden = true;
      tagMeta.textContent = name;
      $$("#tag-arch-filter [data-arch]").forEach((item) => item.setAttribute("aria-pressed", String(!item.dataset.arch)));
    } else {
      searchState.query = name;
      searchState.entries = [];
      searchState.selected = "";
      searchExamples.hidden = true;
      resultsMeta.textContent = "";
    }
    renderLoading(area, tags ? pick("正在加载标签…", "Loading tags…") : pick("正在搜索 Docker Hub…", "Searching Docker Hub…"), tags ? 4 : 2, tags ? "chip" : "row");
  }
  try {
    const data = await catalogPage(url, tags, controller.signal);
    if (pendingCatalog?.controller !== controller) return;
    state.count = data.count;
    state.page = page;
    state.next = data.next;
    if (tags) {
      for (const entry of data.rows) {
        if (!(entry.full_size > 0)) continue;
        const key = canonicalRefKey(`${name}:${entry.name}`);
        if (tagSizeMap.size >= 512) tagSizeMap.delete(tagSizeMap.keys().next().value);
        tagSizeMap.set(key, entry.full_size);
      }
      tagState.items = data.rows;
      tagState.status = "loaded";
      tagMeta.textContent = pick(`${name} · ${state.count} 个标签`, `${name} · ${state.count} tags`);
      tagTools.hidden = !data.rows.length;
      renderTags();
      renderPackList();
      announce(tagMeta.textContent);
    } else {
      searchState.entries = data.rows;
      searchState.status = data.rows.length ? "results" : "empty";
      renderSearchArea();
      announce(resultsMeta.textContent || pick("没有匹配的镜像", "No matching images"));
    }
    if (navigation) area.scrollIntoView({ block: "nearest" });
  } catch (error) {
    if (pendingCatalog?.controller !== controller) return;
    if (navigation) {
      toast(error.message);
    } else {
      state.status = "error";
      state.errorMessage = error.rawMessage || error.message;
      state.errorStatus = error.status || 0;
      state.errorCode = error.code || "";
      if (tags) renderTags();
      else renderSearchArea();
    }
  } finally {
    if (pendingCatalog?.controller === controller) {
      finishCatalog();
      updatePageControls(tags);
    }
  }
};

const runSearch = () => loadCatalog(false, queryInput.value);
const loadTags = (image) => loadCatalog(true, image);
const backToSearch = () => {
  stopCatalog();
  showCatalog(false);
  const active = results.querySelector('[aria-pressed="true"]');
  (active || queryInput).focus({ preventScroll: true });
};
const browsePage = (tags, delta) => {
  const state = tags ? tagState : searchState;
  loadCatalog(tags, tags ? state.image : state.query, state.page + delta, true);
};

searchForm.addEventListener("submit", (event) => {
  event.preventDefault();
  runSearch();
});
queryInput.addEventListener("input", () => {
  stopCatalog();
  if (!tagPane.hidden) showCatalog(false);
});
searchPrev.addEventListener("click", () => browsePage(false, -1));
resultsMore.addEventListener("click", () => browsePage(false, 1));
tagPrev.addEventListener("click", () => browsePage(true, -1));
tagsMore.addEventListener("click", () => browsePage(true, 1));
searchStop.addEventListener("click", backToSearch);
tagStop.addEventListener("click", () => {
  stopCatalog();
  (tagPane.hidden ? queryInput : tagFilter).focus();
});
$("#tags-back").addEventListener("click", backToSearch);
tagButton.addEventListener("click", () => loadTags(queryInput.value));
$$("[data-quick-search]").forEach((button) => {
  button.addEventListener("click", () => {
    queryInput.value = button.dataset.quickSearch;
    loadTags(queryInput.value);
  });
});
$(".accel-explorer").addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.isComposing) return;
  if (pendingCatalog || (!tagPane.hidden && !tagFilter.value)) {
    event.preventDefault();
    backToSearch();
  }
});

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
  editingPack = true;
  renderPackList();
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
  const duplicates = Array.from(duplicateSetFor(lines));
  if (duplicates.length) return { kind: "dup", items: duplicates };
  const invalid = invalidImages(lines);
  if (invalid.length) return { kind: "invalid", items: invalid };
  if (!platformValid(platform) || (platformSelect.value === "custom" && !platform)) return { kind: "platform" };
  return null;
};

const summaryText = (lines, platform, compressed) => pick(
  `${lines.length} 个镜像 · ${platform || "linux/amd64"} · ${compressed ? "压缩层" : "未压缩层"}`,
  `${lines.length} image${lines.length === 1 ? "" : "s"} · ${platform || "linux/amd64"} · ${compressed ? "compressed layers" : "uncompressed layers"}`
);

const renderReady = (payload, lines, platform, compressed, { deadline, used = false, expired = false }) => {
  downloadState = {
    kind: "ready",
    payload,
    lines,
    platform,
    compressed,
    deadline,
    used,
    expired,
  };

  const current = downloadState;
  const card = create("div", "download-ready");
  const head = create("div", "ui-card__head download-head");
  const text = create("div");
  text.append(create("p", "ui-card__title", pick("离线包已就绪", "Offline pack ready")), create("p", "ui-card__desc", summaryText(lines, platform, compressed)));
  const platforms = Array.from(new Set((payload.platforms || []).filter(Boolean)));
  const layerSize = formatSize(payload.layer_bytes);
  const actual = platforms.join(", ") || platform;
  text.querySelector(".ui-card__desc").textContent = summaryText(lines, actual, compressed)
    + (layerSize ? pick(` · 镜像层 ${layerSize}`, ` · ${layerSize} of layers`) : "");
  head.append(text);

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
    if (downloadState !== current) return;
    window.clearInterval(countdown);
    downloadState.used = !isExpired;
    downloadState.expired = Boolean(isExpired);
    link.removeAttribute("href");
    link.setAttribute("aria-disabled", "true");
    link.querySelector("span").textContent = labelText || pick("链接已使用", "Link used");
    card.dataset.state = "used";
    regen.hidden = false;
    expiry.textContent = message;
  };
  const tick = () => {
    const left = Math.max(0, Math.ceil((deadline - performance.now()) / 1000));
    if (left === 0) {
      expire(pick("链接已过期，请重新生成。", "Link expired. Click Regenerate to create a new one."), pick("链接已过期", "Link expired"), true);
      return;
    }
    const timeText = `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")}`;
    expiry.textContent = pick(`${timeText} 后失效 · 链接只能下载一次`, `Expires in ${timeText} · Single-use download link`);
  };
  window.clearInterval(countdown);
  if (downloadState.used) {
    expire(pick("下载已开始。如需再次下载，可重新生成离线包。", "Download started. Regenerate to download again."), pick("链接已使用", "Link used"), false);
  } else if (downloadState.expired) {
    expire(pick("链接已过期，请重新生成。", "Link expired. Click Regenerate to create a new one."), pick("链接已过期", "Link expired"), true);
  } else {
    tick();
    if (!downloadState.expired) countdown = window.setInterval(tick, 1000);
  }
  link.addEventListener("click", (event) => {
    if (!current.used && performance.now() >= deadline) tick();
    if (downloadState !== current || current.used || current.expired) { event.preventDefault(); return; }
    current.used = true;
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

const showPackProgress = (slow = false) => {
  const count = imageLines().length;
  const message = slow
    ? pick("正在等待镜像仓库响应，可以取消并保留清单。", "Waiting for the registry. Cancel to keep the list for later.")
    : pick(`正在校验 ${count} 个镜像…`, `Checking ${count} image(s)…`);
  renderLoading(download, message, 0);
};

offlineForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (pendingPack || (downloadState.kind === "ready" && !downloadState.used && !downloadState.expired)) return;
  const lines = imageLines();
  const platform = selectedPlatform();
  const problem = validatePack(lines, platform);
  if (problem) {
    showPackError(problem);
    return;
  }
  invalidateDownload();
  packError.hidden = true;
  packErrorState = null;
  brokenDetails.clear();
  editingPack = false;
  renderPackList();
  const controller = new AbortController();
  pendingPack = controller;
  const { signal } = controller;
  const compressedLayers = compressedToggle.checked;
  packSubmit.hidden = true;
  packCancel.hidden = false;
  showPackProgress();
  const timer = setTimeout(() => {
    if (pendingPack === controller) showPackProgress(true);
  }, 3000);
  try {
    const clock = {};
    const payload = await api("/api/offline/prepare", {
      method: "POST",
      signal,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        images: lines, platform, validate: true,
        strict_platform: Boolean(platform), compressed_layers: compressedLayers,
      }),
    }, 180000, clock);
    if (pendingPack !== controller) return;
    const expires = Date.parse(payload.expires_at);
    if (typeof payload.download_url !== "string" || !/^\/api\/offline\/[a-f0-9]{48}$/.test(payload.download_url)
        || !Number.isFinite(expires) || (payload.validated != null && typeof payload.validated !== "boolean")
        || (payload.platforms != null && (!Array.isArray(payload.platforms) || payload.platforms.length > lines.length
          || payload.platforms.some((item) => typeof item !== "string" || item.length > 128)))) {
      throw Object.assign(new Error(errorCodeReason("INVALID_RESPONSE")), { code: "INVALID_RESPONSE" });
    }
    // Use the server's clock and include time spent reading a slow body or
    // waiting on legacy HEAD validation. A locale change keeps this deadline.
    const deadline = clock.received + Math.min(expires - clock.server, 5 * 60 * 1000);
    // A prepared link without server-side validation still needs one HEAD.
    if (!payload.validated) await api(payload.download_url, { method: "HEAD", signal }, 180000);
    if (pendingPack !== controller) return;
    renderReady(payload, lines, platform, compressedLayers, { deadline });
    if (!downloadState.expired) announce(pick("离线包已就绪，可以下载", "Offline pack is ready for download"));
  } catch (error) {
    if (pendingPack !== controller) return;
    const brokenEntries = (error.issues || []).filter((item) => lines.includes(item?.image)).slice(0, lines.length).map((item) => ({
      ref: item.image, code: item.code || "", availablePlatforms: item.available_platforms || [],
    }));
    brokenDetails = new Map(brokenEntries.map((item) => [item.ref, item]));
    renderPackList();
    downloadState = {
      kind: "error", brokenEntries,
      rawMessage: error.rawMessage || error.message, status: error.status || 0,
      code: error.code || "", availablePlatforms: error.availablePlatforms || null,
    };
    renderDownloadError();
    announce(pick("离线包生成失败", "Offline pack build failed"));
  } finally {
    clearTimeout(timer);
    if (pendingPack === controller) {
      pendingPack = null;
      packSubmit.hidden = downloadState.kind === "ready";
      packCancel.hidden = true;
    }
  }
});

window.addEventListener("pagehide", () => {
  if (pendingPack) invalidateDownload();
  if (probeController) runProbe();
  stopCatalog();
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
    if (pendingPack) showPackProgress();
    if (probeController) probeBtn.querySelector("span").textContent = pick("取消", "Cancel");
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
    if (searchState.status !== "loading") renderSearchArea();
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
