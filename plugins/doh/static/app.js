/* DoH endpoint page.
   The endpoint URL is derived from the page's own origin and pathname; the
   shared ui-kit owns theme resolution, i18n, and clipboard/toast behaviour. */

const i18n = window.NREUI && window.NREUI.i18n;
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["DNS over HTTPS 配置", "DNS over HTTPS Setup"],
    hero_title: ["把当前入口复制到安全 DNS", "Copy this endpoint into Secure DNS"],
    hero_lede: [
      "这是 DNS over HTTPS（DoH），不是 DNS over TLS。下面的地址由当前页面路径生成，从子路径打开时会自动带上子路径；复制后整段粘贴到浏览器或系统的加密 DNS 设置里。",
      "This is DNS over HTTPS (DoH), not DNS over TLS. The URL below is derived from the current page path (including any subpath). Copy the full URL into your browser or OS encrypted DNS settings."
    ],
    endpoint_title: ["DoH 端点地址", "DoH Endpoint URL"],
    endpoint_desc: ["RFC 8484 端点，跟随当前页面路径生成。", "RFC 8484 endpoint derived from the current page path."],
    current_entry: ["当前入口", "Current Endpoint"],
    copy_url: ["复制地址", "Copy URL"],
    hint_prefix: ["填完整的 ", "Enter the full "],
    hint_suffix: [" 地址，不要只填主机名；复制失败时点一下地址可全选，再手动复制。", " URL rather than just the hostname. If copy fails, click the URL to select all and copy manually."],
    help_summary: ["配置步骤：Chrome / Edge 与 Windows 11", "Setup guide: Chrome / Edge & Windows 11"],
    help_intro: [
      "把上面的整段地址粘贴到对应设置。系统级加密 DNS 生效后，浏览器里不必重复配置；只配浏览器则只影响该浏览器。",
      "Paste the full URL above into the corresponding setting. Once system-wide encrypted DNS is active, browser configuration is optional; configuring only the browser affects that browser alone."
    ],
    step_browser: [
      "Chrome：⋮ → 设置 → 隐私和安全 → 安全 → 使用安全 DNS → 自定义，粘贴整段地址。Edge：「隐私、搜索和服务」→ 安全 → 使用安全 DNS → 自定义，其余相同。",
      "Chrome: ⋮ → Settings → Privacy and security → Security → Use secure DNS → Custom, then paste the full URL. Edge: Privacy, search, and services → Security → Use secure DNS → Custom."
    ],
    step_win11: [
      "设置 → 网络和 Internet → 当前网络（以太网或 WLAN）→ DNS 服务器分配 → 编辑 → IPv4 手动，打开加密 DNS，模板选「手动」并粘贴整段地址后保存。",
      "Settings → Network & internet → active adapter (Ethernet or Wi-Fi) → DNS server assignment → Edit → Manual (IPv4), enable DNS over HTTPS with Manual template, paste the URL, and save."
    ],
    click_select: ["点击全选", "Click to select all"],
    copy_ok: ["已复制地址。", "Endpoint URL copied."],
    copy_fail: ["复制失败，请手动选择地址。", "Copy failed. Please select and copy the URL manually."]
  });
}

const t = (key, fallback) => (i18n && typeof i18n.t === "function" ? i18n.t(key, fallback) : fallback || key);

const publicBase = () => {
  const origin = window.location.origin.replace(/\/$/, "");
  let pathname = String(window.location.pathname || "/");
  pathname = pathname.replace(/\/index\.html$/i, "");
  pathname = pathname.replace(/\/+$/, "");
  return origin + pathname;
};

const dohUrl = publicBase() + "/dns-query";

const urlNode = document.querySelector("#doh-url");
const copyButton = document.querySelector("#copy-doh-url");
const statusNode = document.querySelector("#copy-status");
let lastStatusKey = "";

if (urlNode) {
  urlNode.textContent = dohUrl;
}

const showStatus = (key, state) => {
  if (!statusNode) {
    return;
  }
  lastStatusKey = key || "";
  const message = key ? t(key) : "";
  statusNode.hidden = !message;
  statusNode.textContent = message;
  if (state) {
    statusNode.dataset.state = state;
  } else {
    delete statusNode.dataset.state;
  }
};

const copyText = (text) => {
  if (window.NREUI && typeof window.NREUI.copyText === "function") {
    return Promise.resolve(window.NREUI.copyText(text));
  }
  if (navigator.clipboard && navigator.clipboard.writeText) {
    return navigator.clipboard.writeText(text).then(
      () => true,
      () => false
    );
  }
  return Promise.resolve(false);
};

const setBusy = (busy) => {
  if (!copyButton) {
    return;
  }
  if (window.NREUI && typeof window.NREUI.setBusy === "function") {
    window.NREUI.setBusy(copyButton, busy);
    return;
  }
  copyButton.disabled = busy;
};

const selectUrl = () => {
  if (!urlNode) {
    return;
  }
  const selection = window.getSelection ? window.getSelection() : null;
  if (!selection) {
    return;
  }
  const range = document.createRange();
  range.selectNodeContents(urlNode);
  selection.removeAllRanges();
  selection.addRange(range);
};

const syncDynamicCopy = () => {
  if (urlNode) {
    urlNode.title = t("click_select", "点击全选");
  }
  if (lastStatusKey && statusNode && !statusNode.hidden) {
    statusNode.textContent = t(lastStatusKey);
  }
};

if (urlNode) {
  syncDynamicCopy();
  urlNode.addEventListener("click", selectUrl);
}

if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(syncDynamicCopy);
}

if (copyButton) {
  copyButton.addEventListener("click", async () => {
    setBusy(true);
    try {
      const copied = await copyText(dohUrl);
      if (copied) {
        showStatus("copy_ok", "success");
      } else {
        selectUrl();
        showStatus("copy_fail", "error");
      }
    } catch (_error) {
      selectUrl();
      showStatus("copy_fail", "error");
    } finally {
      setBusy(false);
    }
  });
}
