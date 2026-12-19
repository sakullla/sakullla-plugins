/* DoH endpoint, online DNS diagnostics & multi-platform setup page.
   Zero external requests; strict CSP compliant. Theme resolution, i18n, and
   clipboard helpers come from the shared ui-kit. */

const i18n = window.NREUI && window.NREUI.i18n;
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["DNS over HTTPS 配置", "DNS over HTTPS Setup"],
    hero_title: ["把当前入口复制到安全 DNS", "Copy this endpoint into Secure DNS"],
    hero_lede: [
      "这是 DNS over HTTPS（DoH），不是 DNS over TLS。下面的地址由当前页面路径生成，从子路径打开时会自动带上子路径；复制后整段粘贴到浏览器或系统的加密 DNS 设置里。",
      "This is DNS over HTTPS (DoH), not DNS over TLS. The URL below is derived from the current page path (including any subpath). Copy the full URL into your browser or OS encrypted DNS settings."
    ],
    theme_toggle: ["切换深浅色", "Toggle light/dark theme"],
    endpoint_title: ["DoH 端点地址", "DoH Endpoint URL"],
    endpoint_desc: ["RFC 8484 端点，跟随当前页面路径生成。", "RFC 8484 endpoint derived from the current page path."],
    current_entry: ["当前入口", "Current Endpoint"],
    https_preview_badge: ["HTTPS 预览", "HTTPS Preview"],
    http_warn_title: ["当前通过明文 HTTP 访问", "Viewing over unencrypted HTTP"],
    http_warn_body: [
      "浏览器与操作系统配置 DoH 时要求使用正式 HTTPS 证书，当前地址仅用于调试或预览。",
      "Browsers and OS encrypted DNS require a valid HTTPS certificate. The current HTTP URL is for debugging or preview only."
    ],
    preview_https: ["预览 HTTPS 地址", "Preview HTTPS URL"],
    show_actual_url: ["切回当前地址", "Show actual URL"],
    copy_url: ["复制地址", "Copy URL"],
    copied_short: ["已复制", "Copied"],
    show_qr: ["二维码", "QR Code"],
    hint_prefix: ["填完整的 ", "Enter the full "],
    hint_suffix: [
      " 地址，不要只填主机名；复制失败时点一下地址可全选，再手动复制。",
      " URL rather than just the hostname. If copy fails, click the URL to select all and copy manually."
    ],
    click_select: ["点击全选", "Click to select all"],
    copy_ok: ["已复制地址。", "Endpoint URL copied."],
    copy_fail: ["复制失败，请手动选择地址。", "Copy failed. Please select and copy the URL manually."],

    diag_title: ["在线 DNS 解析诊断台", "Online DNS Diagnostics"],
    diag_desc: [
      "通过同源 /resolve 与 RFC 8484 链路实时测试解析结果与耗时。",
      "Test live DNS resolution and latency through the same-origin /resolve and RFC 8484 endpoints."
    ],
    diag_status_idle: ["待测试", "Ready"],
    diag_status_loading: ["查询中…", "Querying…"],
    diag_domain_label: ["查询域名", "Domain name"],
    diag_domain_placeholder: ["输入域名，例如 example.com", "Enter a domain, e.g. example.com"],
    diag_type_label: ["记录类型", "Record type"],
    diag_query_btn: ["解析查询", "Lookup"],
    diag_self_test_btn: ["测试当前 DoH 入口", "Test DoH Endpoint"],
    diag_chips_label: ["快捷示例", "Quick examples"],
    diag_examples: ["常用示例：", "Examples:"],
    diag_retry: ["重试", "Retry"],
    diag_empty_title: ["输入域名立即验证解析", "Enter a domain to test resolution"],
    diag_empty_desc: [
      "选择记录类型并按 Enter 发起查询，或点击「测试当前 DoH 入口」同时验证 RFC 8484 与 DNS JSON 链路。",
      "Choose a record type and press Enter to query, or click Test DoH Endpoint to verify both RFC 8484 and DNS JSON."
    ],
    diag_no_records_title: ["响应中无匹配记录", "No records returned"],
    diag_no_records_desc: [
      "上游已正常响应（状态码：{status}），但该记录类型下没有 Answer 条目。",
      "Upstream responded cleanly (status: {status}) with no Answer records for this query type."
    ],
    diag_invalid_domain: ["请输入合法的域名（例如 example.com）。", "Please enter a valid domain name (e.g. example.com)."],
    diag_failed: ["解析请求失败：{reason}", "DNS lookup failed: {reason}"],
    diag_timeout: ["请求超时，请检查上游网络连通性。", "Request timed out. Check upstream network connectivity."],
    diag_http_err: ["服务端返回 HTTP {code}", "Server returned HTTP {code}"],
    diag_meta_summary: ["{count} 条记录 · 标志：{flags}", "{count} record(s) · Flags: {flags}"],
    diag_authority_tag: ["权威段", "Authority"],
    diag_raw_json: ["查看原始 DNS JSON 响应", "Inspect raw DNS JSON response"],
    diag_copy_value: ["复制", "Copy"],
    diag_selftest_running: ["正在验证 /resolve 与 /dns-query（RFC 8484）链路…", "Testing /resolve and /dns-query (RFC 8484)…"],
    diag_selftest_json_ok: ["DNS JSON (/resolve)：正常（{ms} ms）", "DNS JSON (/resolve): OK ({ms} ms)"],
    diag_selftest_json_fail: ["DNS JSON (/resolve)：失败（{reason}）", "DNS JSON (/resolve): Failed ({reason})"],
    diag_selftest_wire_ok: ["RFC 8484 (/dns-query)：正常（{ms} ms）", "RFC 8484 (/dns-query): OK ({ms} ms)"],
    diag_selftest_wire_fail: ["RFC 8484 (/dns-query)：失败（{reason}）", "RFC 8484 (/dns-query): Failed ({reason})"],
    col_name: ["名称", "Name"],
    col_type: ["类型", "Type"],
    col_ttl: ["TTL", "TTL"],
    col_data: ["解析数据", "Data"],
    col_action: ["操作", "Action"],

    guides_title: ["全平台客户端配置向导", "Client Setup Guide"],
    guides_desc: [
      "按设备或工具选择对应指引；系统级加密 DNS 生效后，浏览器无需重复配置。",
      "Select your platform or CLI tool below. Once system-wide encrypted DNS is active, browser setup is optional."
    ],
    guides_tabs_aria: ["客户端平台", "Client platforms"],
    tab_apple: ["Apple（iOS / macOS）", "Apple (iOS / macOS)"],
    apple_profile_title: ["一键生成加密 DNS 描述文件（.mobileconfig）", "Generate Encrypted DNS Profile (.mobileconfig)"],
    apple_profile_desc: [
      "在浏览器本地生成标准 Apple DNS 配置描述文件，零数据上传；支持 iOS 14+、iPadOS 14+ 与 macOS 11+。",
      "Generated locally in your browser with zero external requests. Supports iOS 14+, iPadOS 14+, and macOS 11+."
    ],
    apple_profile_label: ["描述文件名称", "Profile display name"],
    apple_profile_placeholder: ["描述文件名称", "Profile display name"],
    apple_download_btn: ["下载 .mobileconfig", "Download .mobileconfig"],
    apple_step1_title: ["iOS / iPadOS 安装", "Install on iOS / iPadOS"],
    apple_step1_body: [
      "使用 Safari 下载描述文件后，打开「设置 → 已下载描述文件」（或「通用 → VPN 与设备管理」），点按安装并确认，随后在「DNS」中选中该配置。",
      "Download with Safari, open Settings → Profile Downloaded (or General → VPN & Device Management), install it, then select it under DNS."
    ],
    apple_step2_title: ["macOS 安装", "Install on macOS"],
    apple_step2_body: [
      "双击下载的 .mobileconfig 文件，打开「系统设置 → 隐私与安全性 → 描述文件」，选中该描述文件并点击安装即可全局生效。",
      "Double-click the downloaded .mobileconfig file, open System Settings → Privacy & Security → Profiles, and install it."
    ],
    win_step1_title: ["系统设置界面配置", "Windows Settings UI"],
    step_win11: [
      "设置 → 网络和 Internet → 当前网络（以太网或 WLAN）→ DNS 服务器分配 → 编辑 → IPv4 手动，打开加密 DNS，模板选「手动」并粘贴整段地址后保存。",
      "Settings → Network & internet → active adapter (Ethernet or Wi-Fi) → DNS server assignment → Edit → Manual (IPv4), enable DNS over HTTPS with Manual template, paste the URL, and save."
    ],
    win_step2_title: ["PowerShell 参考命令（管理员）", "PowerShell Reference (Administrator)"],
    win_step2_body: [
      "将下方命令中的服务器 IP 替换为当前 DoH 入口解析出的公网 IP 后执行：",
      "Replace the placeholder IP below with the resolved public IP of your DoH host and run as Administrator:"
    ],
    step_browser: [
      "Chrome：⋮ → 设置 → 隐私和安全 → 安全 → 使用安全 DNS → 自定义，粘贴整段地址。Edge：「隐私、搜索和服务」→ 安全 → 使用安全 DNS → 自定义，其余相同。",
      "Chrome: ⋮ → Settings → Privacy and security → Security → Use secure DNS → Custom, then paste the full URL. Edge: Privacy, search, and services → Security → Use secure DNS → Custom."
    ],
    step_firefox: [
      "Firefox：设置 → 隐私与安全 → 基于 HTTPS 的 DNS → 选择「加强保护」或「最高保护」→ 提供商选「自定义」，粘贴整段 DoH 地址。",
      "Firefox: Settings → Privacy & Security → DNS over HTTPS → choose Increased or Max Protection → Custom provider, then paste the full URL."
    ],
    android_notice_title: ["Android 原生加密 DNS 说明", "Note on Android Native Private DNS"],
    android_notice_body: [
      "Android 系统自带的「私人 DNS」仅支持 DoT（DNS over TLS），不支持 DoH。如需在 Android 使用当前 DoH 地址，请使用以下客户端：",
      "Android's built-in Private DNS only supports DNS over TLS (DoT), not DoH. To use this DoH endpoint on Android, configure one of the apps below:"
    ],
    android_step1: [
      "安装并打开 Intra 或 RethinkDNS → 配置 → 选择自定义 DNS over HTTPS（DoH）服务器 → 粘贴完整 https:// 端点地址并启用保护。",
      "Install Intra or RethinkDNS → Configure → choose Custom DNS over HTTPS (DoH) server → paste the full https:// endpoint URL and enable."
    ],
    android_step2: [
      "打开 AdGuard → DNS 保护 → DNS 服务器 → 添加自定义 DNS 服务器，直接粘贴完整 DoH 地址并保存启用。",
      "Open AdGuard → DNS Protection → DNS Server → Add custom DNS server, paste the full DoH URL, and save."
    ],
    cli_json_title: ["curl（DNS JSON /resolve）", "curl (DNS JSON /resolve)"],
    cli_rfc_title: ["curl（RFC 8484 二进制查询）", "curl (RFC 8484 binary wire query)"],
    copy_cmd: ["复制命令", "Copy command"],
    help_summary: ["常见问题：DoH 与系统配置说明", "FAQ: DoH & system configuration notes"],
    help_intro: [
      "把上面的整段地址粘贴到对应设置。系统级加密 DNS 生效后，浏览器里不必重复配置；只配浏览器则只影响该浏览器。",
      "Paste the full URL above into the corresponding setting. Once system-wide encrypted DNS is active, browser configuration is optional; configuring only the browser affects that browser alone."
    ],
    help_note: [
      "本入口兼容 RFC 8484（GET/POST application/dns-message）以及标准 DNS JSON（GET /resolve）。所有配置导出与二维码均在本地浏览器生成，不向外部发起请求。",
      "This endpoint supports RFC 8484 (GET/POST application/dns-message) and standard DNS JSON (GET /resolve). Profile downloads and QR codes are generated locally with zero external requests."
    ],
    qr_dialog_title: ["扫码获取 DoH 入口地址", "Scan DoH Endpoint QR Code"],
    qr_dialog_desc: [
      "使用手机相机或客户端扫描下方二维码，本地实时生成。",
      "Scan with your phone camera or DNS app. Generated locally in your browser."
    ],
    qr_img_label: ["DoH 端点二维码", "DoH endpoint QR code"],
    qr_too_long: [
      "当前 DoH 地址过长，无法生成二维码，请直接点击下方按钮复制地址。",
      "This DoH URL is too long to encode as a QR code. Copy the URL directly using the button below."
    ],
    close: ["关闭", "Close"]
  });
}

const t = (key, paramsOrFallback, maybeParams) =>
  i18n && typeof i18n.t === "function"
    ? i18n.t(key, paramsOrFallback, maybeParams)
    : typeof paramsOrFallback === "string"
      ? paramsOrFallback
      : key;

const publicBase = () => {
  const origin = window.location.origin.replace(/\/$/, "");
  let pathname = String(window.location.pathname || "/");
  pathname = pathname.replace(/\/index\.html$/i, "");
  pathname = pathname.replace(/\/+$/, "");
  return origin + pathname;
};

const actualBase = publicBase();
const actualDohUrl = actualBase + "/dns-query";
const actualResolveUrl = actualBase + "/resolve";
const isPlainHttp = window.location.protocol === "http:";
const httpsPreviewBase = actualBase.replace(/^http:\/\//i, "https://");
const httpsPreviewDohUrl = httpsPreviewBase + "/dns-query";
const httpsPreviewResolveUrl = httpsPreviewBase + "/resolve";

let previewHttps = false;
let copyResetTimer = null;
let lastStatusKey = "";
let lastDiagState = { kind: "idle" };
let lastSelfTestState = null;

const currentDohUrl = () => (previewHttps ? httpsPreviewDohUrl : actualDohUrl);
const currentResolveUrl = () => (previewHttps ? httpsPreviewResolveUrl : actualResolveUrl);

// DOM elements
const urlNode = document.querySelector("#doh-url");
const endpointBadge = document.querySelector("#endpoint-badge");
const httpWarning = document.querySelector("#http-warning");
const previewHttpsBtn = document.querySelector("#preview-https-btn");
const copyButton = document.querySelector("#copy-doh-url");
const copyLabel = document.querySelector("#copy-doh-label");
const statusNode = document.querySelector("#copy-status");
const qrOpenBtn = document.querySelector("#qr-open-btn");
const qrDialog = document.querySelector("#qr-dialog");
const qrBox = document.querySelector("#qr-box");
const qrUrlCaption = document.querySelector("#qr-url-caption");
const qrCopyBtn = document.querySelector("#qr-copy-btn");
const qrCloseBtn = document.querySelector("#qr-close-btn");
const qrCloseX = document.querySelector("#qr-close-x");

const diagForm = document.querySelector("#diag-form");
const diagDomain = document.querySelector("#diag-domain");
const diagType = document.querySelector("#diag-type");
const diagSubmit = document.querySelector("#diag-submit");
const diagSelfTestBtn = document.querySelector("#diag-self-test");
const diagSelfTestBox = document.querySelector("#diag-self-test-result");
const diagStatusBadge = document.querySelector("#diag-status-badge");
const diagLatency = document.querySelector("#diag-latency");
const diagErrorBox = document.querySelector("#diag-error");
const diagErrorText = document.querySelector("#diag-error-text");
const diagRetryBtn = document.querySelector("#diag-retry");
const diagEmpty = document.querySelector("#diag-empty");
const diagEmptyTitle = document.querySelector("#diag-empty-title");
const diagEmptyDesc = document.querySelector("#diag-empty-desc");
const diagResults = document.querySelector("#diag-results");
const diagMeta = document.querySelector("#diag-meta");
const diagTbody = document.querySelector("#diag-tbody");
const diagRawPre = document.querySelector("#diag-raw-pre");

const appleProfileName = document.querySelector("#apple-profile-name");
const downloadMobileconfigBtn = document.querySelector("#download-mobileconfig");
const platformTabs = [...document.querySelectorAll(".doh-platform-tabs .ui-tab")];
const platformPanels = [...document.querySelectorAll(".doh-guide-panel")];

const RCODE_NAMES = {
  0: "NOERROR",
  1: "FORMERR",
  2: "SERVFAIL",
  3: "NXDOMAIN",
  4: "NOTIMP",
  5: "REFUSED"
};

const RRTYPE_NAMES = {
  1: "A",
  2: "NS",
  5: "CNAME",
  6: "SOA",
  12: "PTR",
  15: "MX",
  16: "TXT",
  28: "AAAA",
  33: "SRV",
  43: "DS",
  46: "RRSIG",
  48: "DNSKEY",
  52: "TLSA",
  64: "SVCB",
  65: "HTTPS",
  255: "ANY",
  257: "CAA"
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

const setBusy = (button, busy) => {
  if (!button) return;
  if (window.NREUI && typeof window.NREUI.setBusy === "function") {
    window.NREUI.setBusy(button, busy);
    return;
  }
  button.disabled = busy;
};

const selectUrl = () => {
  if (!urlNode) return;
  const selection = window.getSelection ? window.getSelection() : null;
  if (!selection) return;
  const range = document.createRange();
  range.selectNodeContents(urlNode);
  selection.removeAllRanges();
  selection.addRange(range);
};

const showStatus = (key, state) => {
  if (!statusNode) return;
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

const clearCopyFeedback = () => {
  if (copyResetTimer) {
    clearTimeout(copyResetTimer);
    copyResetTimer = null;
  }
  if (copyButton) {
    delete copyButton.dataset.copied;
  }
  if (copyLabel) {
    copyLabel.textContent = t("copy_url");
  }
  showStatus("", "");
};

const syncEndpointUI = () => {
  const url = currentDohUrl();
  if (urlNode) {
    urlNode.textContent = url;
    urlNode.title = t("click_select", "点击全选");
  }
  if (httpWarning) {
    httpWarning.hidden = !isPlainHttp;
  }
  if (previewHttpsBtn) {
    previewHttpsBtn.textContent = t(previewHttps ? "show_actual_url" : "preview_https");
  }
  if (endpointBadge) {
    endpointBadge.textContent = t(previewHttps ? "https_preview_badge" : "current_entry");
  }
  syncCommandSnippets();
  if (qrDialog && qrDialog.open) {
    renderQRCode(url);
  }
};

const syncCommandSnippets = () => {
  const doh = currentDohUrl();
  const resolveUrl = currentResolveUrl();
  const winCmd = document.querySelector("#win-ps-cmd");
  const cliJson = document.querySelector("#cli-curl-json");
  const cliRfc = document.querySelector("#cli-curl-rfc");
  const cliDoggo = document.querySelector("#cli-doggo");
  const cliDaemon = document.querySelector("#cli-daemon");

  if (winCmd) {
    winCmd.textContent =
      `Add-DnsClientDohServerAddress -ServerAddress "<DOH_SERVER_IP>" \`\n` +
      `  -DohTemplate "${httpsPreviewDohUrl}" -AllowFallbackToUdp $false -AutoUpgrade $true`;
  }
  if (cliJson) {
    cliJson.textContent = `curl -sS "${resolveUrl}?name=example.com&type=A" | jq .`;
  }
  if (cliRfc) {
    // Minimal RFC 8484 GET query for example.com IN A (ID=0x0000, RD=1)
    const sampleB64 = "AAABAAABAAAAAAAAB2V4YW1wbGUDY29tAAABAAE";
    cliRfc.textContent = `curl -sS -H "accept: application/dns-message" "${doh}?dns=${sampleB64}" | wc -c`;
  }
  if (cliDoggo) {
    cliDoggo.textContent = `doggo example.com A @${doh}`;
  }
  if (cliDaemon) {
    cliDaemon.textContent =
      `# cloudflared\ncloudflared proxy-dns --port 5353 --upstream "${httpsPreviewDohUrl}"\n` +
      `# dnscrypt-proxy (static entry)\nserver_names = ['my-doh']`;
  }
};

// RFC 4122 UUID v4 generator (zero external deps)
const generateUUID = () => {
  if (window.crypto && typeof window.crypto.randomUUID === "function") {
    return window.crypto.randomUUID().toUpperCase();
  }
  const bytes = new Uint8Array(16);
  if (window.crypto && typeof window.crypto.getRandomValues === "function") {
    window.crypto.getRandomValues(bytes);
  } else {
    for (let i = 0; i < 16; i += 1) bytes[i] = Math.floor(Math.random() * 256);
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40;
  bytes[8] = (bytes[8] & 0x3f) | 0x80;
  const hex = [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`.toUpperCase();
};

const escapeXml = (raw) =>
  String(raw == null ? "" : raw)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&apos;");

const buildMobileConfig = (displayName, serverUrl) => {
  const cleanName = String(displayName || "").trim() || "DoH Encrypted DNS";
  const hostSlug = String(window.location.hostname || "doh")
    .toLowerCase()
    .replace(/[^a-z0-9.-]/g, "-")
    .replace(/^-+|-+$/g, "") || "doh";
  const rootUuid = generateUUID();
  const dnsUuid = generateUUID();
  const identifier = `com.sakullla.doh.${hostSlug}`;
  const xmlName = escapeXml(cleanName);
  const xmlUrl = escapeXml(serverUrl);
  const xmlId = escapeXml(identifier);

  return [
    '<?xml version="1.0" encoding="UTF-8"?>',
    '<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">',
    '<plist version="1.0">',
    "<dict>",
    "  <key>PayloadContent</key>",
    "  <array>",
    "    <dict>",
    "      <key>DNSSettings</key>",
    "      <dict>",
    "        <key>DNSProtocol</key>",
    "        <string>HTTPS</string>",
    "        <key>ServerURL</key>",
    `        <string>${xmlUrl}</string>`,
    "      </dict>",
    "      <key>PayloadDescription</key>",
    `      <string>DNS over HTTPS (${xmlName})</string>`,
    "      <key>PayloadDisplayName</key>",
    `      <string>${xmlName}</string>`,
    "      <key>PayloadIdentifier</key>",
    `      <string>${xmlId}.dns</string>`,
    "      <key>PayloadType</key>",
    "      <string>com.apple.dnsSettings.managed</string>",
    "      <key>PayloadUUID</key>",
    `      <string>${dnsUuid}</string>`,
    "      <key>PayloadVersion</key>",
    "      <integer>1</integer>",
    "    </dict>",
    "  </array>",
    "  <key>PayloadDescription</key>",
    `  <string>Configures encrypted DNS over HTTPS via ${xmlUrl}</string>`,
    "  <key>PayloadDisplayName</key>",
    `  <string>${xmlName}</string>`,
    "  <key>PayloadIdentifier</key>",
    `  <string>${xmlId}</string>`,
    "  <key>PayloadRemovalDisallowed</key>",
    "  <false/>",
    "  <key>PayloadType</key>",
    "  <string>Configuration</string>",
    "  <key>PayloadUUID</key>",
    `  <string>${rootUuid}</string>`,
    "  <key>PayloadVersion</key>",
    "  <integer>1</integer>",
    "</dict>",
    "</plist>",
    ""
  ].join("\n");
};

// Minimal zero-dependency ISO/IEC 18004 Byte-mode QR encoder (Versions 1..10, EC Level L).
const QR = (() => {
  // [version, totalCodewords, ecPerBlock, g1Blocks, g1Data, g2Blocks, g2Data, alignCoords]
  const VERSIONS = [
    null,
    [1, 26, 7, 1, 19, 0, 0, []],
    [2, 44, 10, 1, 34, 0, 0, [6, 18]],
    [3, 70, 15, 1, 55, 0, 0, [6, 22]],
    [4, 100, 20, 1, 80, 0, 0, [6, 26]],
    [5, 134, 26, 1, 108, 0, 0, [6, 30]],
    [6, 172, 18, 2, 68, 0, 0, [6, 34]],
    [7, 196, 20, 2, 78, 0, 0, [6, 22, 38]],
    [8, 242, 24, 2, 97, 0, 0, [6, 24, 42]],
    [9, 292, 30, 2, 116, 0, 0, [6, 26, 46]],
    [10, 346, 18, 2, 68, 2, 69, [6, 28, 50]]
  ];

  const gfExp = new Uint8Array(512);
  const gfLog = new Uint8Array(256);
  let x = 1;
  for (let i = 0; i < 255; i += 1) {
    gfExp[i] = x;
    gfLog[x] = i;
    x <<= 1;
    if (x & 0x100) x ^= 0x11d;
  }
  for (let i = 255; i < 512; i += 1) gfExp[i] = gfExp[i - 255];

  const gfMul = (a, b) => (a === 0 || b === 0 ? 0 : gfExp[gfLog[a] + gfLog[b]]);

  const rsPoly = (degree) => {
    let poly = [1];
    for (let i = 0; i < degree; i += 1) {
      const next = new Array(poly.length + 1).fill(0);
      for (let j = 0; j < poly.length; j += 1) {
        next[j] ^= poly[j];
        next[j + 1] ^= gfMul(poly[j], gfExp[i]);
      }
      poly = next;
    }
    return poly;
  };

  const rsEncode = (data, ecLen) => {
    const gen = rsPoly(ecLen);
    const rem = new Uint8Array(ecLen);
    for (let i = 0; i < data.length; i += 1) {
      const factor = data[i] ^ rem[0];
      for (let j = 0; j < ecLen - 1; j += 1) rem[j] = rem[j + 1];
      rem[ecLen - 1] = 0;
      for (let j = 0; j < ecLen; j += 1) rem[j] ^= gfMul(gen[j + 1], factor);
    }
    return rem;
  };

  const bchFormat = (data5) => {
    let d = data5 << 10;
    for (let i = 4; i >= 0; i -= 1) {
      if ((d >> (i + 10)) & 1) d ^= 0x537 << i;
    }
    return ((data5 << 10) | d) ^ 0x5412;
  };

  const bchVersion = (version) => {
    let d = version << 12;
    for (let i = 5; i >= 0; i -= 1) {
      if ((d >> (i + 12)) & 1) d ^= 0x1f25 << i;
    }
    return (version << 12) | d;
  };

  const encode = (text) => {
    const bytes = new TextEncoder().encode(String(text || ""));
    let spec = null;
    for (let v = 1; v < VERSIONS.length; v += 1) {
      const s = VERSIONS[v];
      const cap = s[3] * s[4] + s[5] * s[6];
      const lenBits = v < 10 ? 8 : 16;
      if (Math.ceil((4 + lenBits + bytes.length * 8) / 8) <= cap) {
        spec = s;
        break;
      }
    }
    if (!spec) return null;

    const [version, , ecLen, g1Blocks, g1Data, g2Blocks, g2Data, align] = spec;
    const totalData = g1Blocks * g1Data + g2Blocks * g2Data;
    const bits = [];
    const pushBits = (val, n) => {
      for (let i = n - 1; i >= 0; i -= 1) bits.push((val >> i) & 1);
    };
    pushBits(0b0100, 4); // Byte mode
    pushBits(bytes.length, version < 10 ? 8 : 16);
    for (const b of bytes) pushBits(b, 8);
    const maxBits = totalData * 8;
    for (let i = 0; i < 4 && bits.length < maxBits; i += 1) bits.push(0);
    while (bits.length % 8 !== 0) bits.push(0);

    const codewords = [];
    for (let i = 0; i < bits.length; i += 8) {
      let byte = 0;
      for (let j = 0; j < 8; j += 1) byte = (byte << 1) | bits[i + j];
      codewords.push(byte);
    }
    const pads = [0xec, 0x11];
    for (let idx = 0; codewords.length < totalData; idx += 1) {
      codewords.push(pads[idx & 1]);
    }

    const dataBlocks = [];
    const ecBlocks = [];
    let offset = 0;
    for (let i = 0; i < g1Blocks; i += 1) {
      const block = codewords.slice(offset, offset + g1Data);
      offset += g1Data;
      dataBlocks.push(block);
      ecBlocks.push(rsEncode(block, ecLen));
    }
    for (let i = 0; i < g2Blocks; i += 1) {
      const block = codewords.slice(offset, offset + g2Data);
      offset += g2Data;
      dataBlocks.push(block);
      ecBlocks.push(rsEncode(block, ecLen));
    }

    const finalBytes = [];
    const maxDataLen = Math.max(g1Data, g2Data);
    for (let i = 0; i < maxDataLen; i += 1) {
      for (const blk of dataBlocks) if (i < blk.length) finalBytes.push(blk[i]);
    }
    for (let i = 0; i < ecLen; i += 1) {
      for (const blk of ecBlocks) finalBytes.push(blk[i]);
    }

    const size = version * 4 + 17;
    const isFunc = Array.from({ length: size }, () => new Uint8Array(size));
    const modules = Array.from({ length: size }, () => new Uint8Array(size));

    const setFunc = (r, c, dark) => {
      if (r < 0 || c < 0 || r >= size || c >= size) return;
      isFunc[r][c] = 1;
      modules[r][c] = dark ? 1 : 0;
    };

    const drawFinder = (tr, tc) => {
      for (let dr = -1; dr <= 7; dr += 1) {
        for (let dc = -1; dc <= 7; dc += 1) {
          const r = tr + dr;
          const c = tc + dc;
          if (r < 0 || c < 0 || r >= size || c >= size) continue;
          const border = dr === -1 || dr === 7 || dc === -1 || dc === 7;
          const outer = dr === 0 || dr === 6 || dc === 0 || dc === 6;
          const inner = dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4;
          setFunc(r, c, !border && (outer || inner));
        }
      }
    };
    drawFinder(0, 0);
    drawFinder(0, size - 7);
    drawFinder(size - 7, 0);

    for (let i = 8; i < size - 8; i += 1) {
      setFunc(6, i, i % 2 === 0);
      setFunc(i, 6, i % 2 === 0);
    }

    if (align.length > 0) {
      for (const ar of align) {
        for (const ac of align) {
          if ((ar <= 8 && ac <= 8) || (ar <= 8 && ac >= size - 8) || (ar >= size - 8 && ac <= 8)) continue;
          for (let dr = -2; dr <= 2; dr += 1) {
            for (let dc = -2; dc <= 2; dc += 1) {
              const dist = Math.max(Math.abs(dr), Math.abs(dc));
              setFunc(ar + dr, ac + dc, dist !== 1);
            }
          }
        }
      }
    }

    // Reserve format areas + dark module
    for (let i = 0; i <= 8; i += 1) {
      if (!isFunc[8][i]) setFunc(8, i, false);
      if (!isFunc[i][8]) setFunc(i, 8, false);
    }
    for (let i = size - 8; i < size; i += 1) {
      setFunc(8, i, false);
      setFunc(i, 8, false);
    }
    setFunc(size - 8, 8, true);

    if (version >= 7) {
      const vBits = bchVersion(version);
      for (let i = 0; i < 18; i += 1) {
        const bit = Boolean((vBits >> i) & 1);
        const a = Math.floor(i / 3);
        const b = size - 11 + (i % 3);
        setFunc(a, b, bit);
        setFunc(b, a, bit);
      }
    }

    // Place data bits in zig-zag columns
    let bitIdx = 0;
    const totalBits = finalBytes.length * 8;
    for (let right = size - 1; right >= 1; right -= 2) {
      if (right === 6) right = 5;
      const upward = ((right + 1) & 2) === 0;
      for (let step = 0; step < size; step += 1) {
        const r = upward ? size - 1 - step : step;
        for (let j = 0; j < 2; j += 1) {
          const c = right - j;
          if (!isFunc[r][c]) {
            let dark = 0;
            if (bitIdx < totalBits) {
              dark = (finalBytes[bitIdx >> 3] >> (7 - (bitIdx & 7))) & 1;
              bitIdx += 1;
            }
            modules[r][c] = dark;
          }
        }
      }
    }

    const maskPred = [
      (r, c) => (r + c) % 2 === 0,
      (r) => r % 2 === 0,
      (_, c) => c % 3 === 0,
      (r, c) => (r + c) % 3 === 0,
      (r, c) => (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0,
      (r, c) => ((r * c) % 2) + ((r * c) % 3) === 0,
      (r, c) => (((r * c) % 2) + ((r * c) % 3)) % 2 === 0,
      (r, c) => (((r + c) % 2) + ((r * c) % 3)) % 2 === 0
    ];

    const applyFormat = (grid, mask) => {
      // EC Level L = 01
      const fmt = bchFormat((0b01 << 3) | mask);
      const bit = (i) => (fmt >> i) & 1;
      for (let i = 0; i <= 5; i += 1) grid[8][i] = bit(14 - i);
      grid[8][7] = bit(8);
      grid[8][8] = bit(7);
      grid[7][8] = bit(6);
      for (let i = 9; i < 15; i += 1) grid[14 - i][8] = bit(14 - i);
      for (let i = 0; i < 8; i += 1) grid[8][size - 1 - i] = bit(i);
      for (let i = 8; i < 15; i += 1) grid[size - 15 + i][8] = bit(i);
    };

    const scoreGrid = (grid) => {
      let score = 0;
      for (let r = 0; r < size; r += 1) {
        let run = 1;
        for (let c = 1; c < size; c += 1) {
          if (grid[r][c] === grid[r][c - 1]) {
            run += 1;
            if (run === 5) score += 3;
            else if (run > 5) score += 1;
          } else {
            run = 1;
          }
        }
      }
      for (let c = 0; c < size; c += 1) {
        let run = 1;
        for (let r = 1; r < size; r += 1) {
          if (grid[r][c] === grid[r - 1][c]) {
            run += 1;
            if (run === 5) score += 3;
            else if (run > 5) score += 1;
          } else {
            run = 1;
          }
        }
      }
      for (let r = 0; r < size - 1; r += 1) {
        for (let c = 0; c < size - 1; c += 1) {
          const v = grid[r][c];
          if (v === grid[r][c + 1] && v === grid[r + 1][c] && v === grid[r + 1][c + 1]) score += 3;
        }
      }
      return score;
    };

    let bestGrid = null;
    let bestScore = Infinity;
    for (let mask = 0; mask < 8; mask += 1) {
      const grid = modules.map((row) => Uint8Array.from(row));
      const pred = maskPred[mask];
      for (let r = 0; r < size; r += 1) {
        for (let c = 0; c < size; c += 1) {
          if (!isFunc[r][c] && pred(r, c)) grid[r][c] ^= 1;
        }
      }
      applyFormat(grid, mask);
      const s = scoreGrid(grid);
      if (s < bestScore) {
        bestScore = s;
        bestGrid = grid;
      }
    }
    return { size, grid: bestGrid };
  };

  const toSVG = (text) => {
    const encoded = encode(text);
    if (!encoded) return null;
    const { size, grid } = encoded;
    const quiet = 4;
    const total = size + quiet * 2;
    const parts = [];
    for (let r = 0; r < size; r += 1) {
      for (let c = 0; c < size; c += 1) {
        if (grid[r][c]) {
          parts.push(`M${c + quiet},${r + quiet}h1v1h-1z`);
        }
      }
    }
    const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    svg.setAttribute("viewBox", `0 0 ${total} ${total}`);
    svg.setAttribute("shape-rendering", "crispEdges");
    svg.setAttribute("aria-hidden", "true");
    const bg = document.createElementNS("http://www.w3.org/2000/svg", "rect");
    bg.setAttribute("width", String(total));
    bg.setAttribute("height", String(total));
    bg.setAttribute("fill", "#ffffff");
    const path = document.createElementNS("http://www.w3.org/2000/svg", "path");
    path.setAttribute("d", parts.join(""));
    path.setAttribute("fill", "#0f172a");
    svg.appendChild(bg);
    svg.appendChild(path);
    return svg;
  };

  return { toSVG };
})();

const renderQRCode = (url) => {
  if (!qrBox) return;
  qrBox.replaceChildren();
  const svg = QR.toSVG(url);
  if (svg) {
    qrBox.classList.remove("doh-qr-box--fallback");
    qrBox.appendChild(svg);
  } else {
    qrBox.classList.add("doh-qr-box--fallback");
    const msg = document.createElement("p");
    msg.className = "doh-qr-fallback";
    msg.textContent = t("qr_too_long");
    qrBox.appendChild(msg);
  }
  if (qrUrlCaption) {
    qrUrlCaption.textContent = url;
  }
};

const openQRDialog = () => {
  if (!qrDialog) return;
  renderQRCode(currentDohUrl());
  if (typeof qrDialog.showModal === "function") {
    qrDialog.showModal();
  } else {
    qrDialog.setAttribute("open", "");
  }
  if (qrCloseBtn) {
    qrCloseBtn.focus();
  }
};

const closeQRDialog = () => {
  if (!qrDialog) return;
  if (qrDialog.open && typeof qrDialog.close === "function") {
    qrDialog.close();
  } else {
    qrDialog.removeAttribute("open");
  }
  if (qrOpenBtn) {
    qrOpenBtn.focus();
  }
};

// Diagnostics rendering
const setDiagBadge = (text, variant) => {
  if (!diagStatusBadge) return;
  diagStatusBadge.className = "ui-badge " + (variant || "ui-badge--plain");
  diagStatusBadge.textContent = text;
};

const renderSelfTest = () => {
  if (!diagSelfTestBox) return;
  if (!lastSelfTestState) {
    diagSelfTestBox.hidden = true;
    diagSelfTestBox.replaceChildren();
    return;
  }
  diagSelfTestBox.hidden = false;
  diagSelfTestBox.replaceChildren();
  if (lastSelfTestState.loading) {
    const span = document.createElement("span");
    span.textContent = t("diag_selftest_running");
    diagSelfTestBox.appendChild(span);
    return;
  }
  const items = [
    {
      ok: lastSelfTestState.jsonOk,
      text: lastSelfTestState.jsonOk
        ? t("diag_selftest_json_ok", { ms: lastSelfTestState.jsonMs })
        : t("diag_selftest_json_fail", { reason: lastSelfTestState.jsonErr })
    },
    {
      ok: lastSelfTestState.wireOk,
      text: lastSelfTestState.wireOk
        ? t("diag_selftest_wire_ok", { ms: lastSelfTestState.wireMs })
        : t("diag_selftest_wire_fail", { reason: lastSelfTestState.wireErr })
    }
  ];
  for (const item of items) {
    const wrap = document.createElement("span");
    wrap.className = "doh-selftest__item";
    const badge = document.createElement("span");
    badge.className = "ui-badge " + (item.ok ? "ui-badge--success" : "ui-badge--danger");
    badge.textContent = item.ok ? "OK" : "ERR";
    const text = document.createElement("span");
    text.textContent = item.text;
    wrap.append(badge, text);
    diagSelfTestBox.appendChild(wrap);
  }
};

const renderDiagState = () => {
  if (!diagEmpty || !diagResults || !diagErrorBox) return;
  if (lastDiagState.kind === "idle") {
    setDiagBadge(t("diag_status_idle"), "ui-badge--plain");
    if (diagLatency) diagLatency.hidden = true;
    diagErrorBox.hidden = true;
    diagResults.hidden = true;
    diagEmpty.hidden = false;
    if (diagEmptyTitle) diagEmptyTitle.textContent = t("diag_empty_title");
    if (diagEmptyDesc) diagEmptyDesc.textContent = t("diag_empty_desc");
    return;
  }
  if (lastDiagState.kind === "loading") {
    setDiagBadge(t("diag_status_loading"), "ui-badge--info");
    if (diagLatency) diagLatency.hidden = true;
    diagErrorBox.hidden = true;
    return;
  }
  if (lastDiagState.kind === "error") {
    setDiagBadge("ERROR", "ui-badge--danger");
    if (diagLatency) diagLatency.hidden = true;
    diagResults.hidden = true;
    diagEmpty.hidden = true;
    diagErrorBox.hidden = false;
    if (diagErrorText) {
      diagErrorText.textContent =
        lastDiagState.errorKey === "diag_invalid_domain"
          ? t("diag_invalid_domain")
          : t("diag_failed", { reason: lastDiagState.reasonText || t(lastDiagState.errorKey, lastDiagState.errorParams) });
    }
    return;
  }
  if (lastDiagState.kind === "result") {
    const { payload, latencyMs } = lastDiagState;
    const statusCode = Number(payload.Status || 0);
    const statusName = RCODE_NAMES[statusCode] || `RCODE ${statusCode}`;
    const variant =
      statusCode === 0 ? "ui-badge--success" : statusCode === 3 ? "ui-badge--warning" : "ui-badge--danger";
    setDiagBadge(statusName, variant);
    if (diagLatency) {
      diagLatency.hidden = false;
      diagLatency.textContent = `${latencyMs} ms`;
    }
    diagErrorBox.hidden = true;

    const answers = Array.isArray(payload.Answer) ? payload.Answer : [];
    const authorities = Array.isArray(payload.Authority) ? payload.Authority : [];
    const rows = [
      ...answers.map((rec) => ({ ...rec, section: "answer" })),
      ...authorities.map((rec) => ({ ...rec, section: "authority" }))
    ];

    if (diagRawPre) {
      diagRawPre.textContent = JSON.stringify(payload, null, 2);
    }

    const activeFlags = ["RD", "RA", "AD", "CD", "TC"].filter((flag) => Boolean(payload[flag]));
    if (diagMeta) {
      diagMeta.textContent = t("diag_meta_summary", {
        count: answers.length,
        flags: activeFlags.length ? activeFlags.join(" ") : "—"
      });
    }

    if (diagTbody) {
      diagTbody.replaceChildren();
      for (const rec of rows) {
        const tr = document.createElement("tr");

        const tdName = document.createElement("td");
        tdName.className = "ui-table__mono";
        tdName.textContent = String(rec.name || "");
        if (rec.section === "authority") {
          const authBadge = document.createElement("span");
          authBadge.className = "ui-badge ui-badge--plain";
          authBadge.style.marginInlineStart = "0.4rem";
          authBadge.textContent = t("diag_authority_tag");
          tdName.appendChild(authBadge);
        }

        const tdType = document.createElement("td");
        const typeBadge = document.createElement("span");
        typeBadge.className = "ui-badge ui-badge--plain";
        typeBadge.textContent = RRTYPE_NAMES[rec.type] || String(rec.type || "");
        tdType.appendChild(typeBadge);

        const tdTTL = document.createElement("td");
        tdTTL.className = "ui-table__num";
        tdTTL.textContent = `${Number(rec.TTL || 0)} s`;

        const tdData = document.createElement("td");
        tdData.className = "ui-table__mono";
        tdData.textContent = String(rec.data || "");

        const tdAct = document.createElement("td");
        tdAct.className = "ui-table__actions";
        const rowCopy = document.createElement("button");
        rowCopy.type = "button";
        rowCopy.className = "ui-btn ui-btn--ghost ui-btn--sm";
        rowCopy.textContent = t("diag_copy_value");
        rowCopy.addEventListener("click", async () => {
          const ok = await copyText(String(rec.data || ""));
          if (ok) {
            rowCopy.textContent = t("copied_short");
            setTimeout(() => {
              rowCopy.textContent = t("diag_copy_value");
            }, 1800);
          }
        });
        tdAct.appendChild(rowCopy);

        tr.append(tdName, tdType, tdTTL, tdData, tdAct);
        diagTbody.appendChild(tr);
      }
    }

    if (rows.length === 0) {
      diagResults.hidden = true;
      diagEmpty.hidden = false;
      if (diagEmptyTitle) diagEmptyTitle.textContent = t("diag_no_records_title");
      if (diagEmptyDesc) diagEmptyDesc.textContent = t("diag_no_records_desc", { status: statusName });
    } else {
      diagEmpty.hidden = true;
      diagResults.hidden = false;
    }
  }
};

const isValidDomainInput = (value) => {
  const cleaned = String(value || "").trim().replace(/\.$/, "");
  if (!cleaned || cleaned.length > 253) return false;
  return cleaned.split(".").every((label) => /^[a-zA-Z0-9_-]{1,63}$/.test(label));
};

const runDiagLookup = async (domainRaw, rrTypeRaw) => {
  const domain = String(domainRaw || "").trim().replace(/\.$/, "");
  const rrType = String(rrTypeRaw || "A").trim().toUpperCase() || "A";
  if (!isValidDomainInput(domain)) {
    lastDiagState = { kind: "error", errorKey: "diag_invalid_domain" };
    renderDiagState();
    return;
  }
  lastDiagState = { kind: "loading" };
  renderDiagState();
  setBusy(diagSubmit, true);

  const controller = typeof AbortController === "function" ? new AbortController() : null;
  const timeout = controller ? setTimeout(() => controller.abort(), 8000) : null;
  const started = performance.now();
  try {
    const queryUrl = `${actualResolveUrl}?name=${encodeURIComponent(domain)}&type=${encodeURIComponent(rrType)}`;
    const response = await fetch(queryUrl, {
      method: "GET",
      headers: { Accept: "application/dns-json" },
      cache: "no-store",
      signal: controller ? controller.signal : undefined
    });
    const elapsed = Math.max(1, Math.round(performance.now() - started));
    if (!response.ok) {
      lastDiagState = { kind: "error", errorKey: "diag_http_err", errorParams: { code: response.status } };
      renderDiagState();
      return;
    }
    const payload = await response.json();
    lastDiagState = { kind: "result", payload, latencyMs: elapsed };
    renderDiagState();
  } catch (err) {
    if (err && err.name === "AbortError") {
      lastDiagState = { kind: "error", errorKey: "diag_timeout" };
    } else {
      lastDiagState = { kind: "error", reasonText: err && err.message ? err.message : "network error" };
    }
    renderDiagState();
  } finally {
    if (timeout) clearTimeout(timeout);
    setBusy(diagSubmit, false);
  }
};

const runEndpointSelfTest = async () => {
  setBusy(diagSelfTestBtn, true);
  lastSelfTestState = { loading: true };
  renderSelfTest();

  const state = {
    loading: false,
    jsonOk: false,
    jsonMs: 0,
    jsonErr: "",
    wireOk: false,
    wireMs: 0,
    wireErr: ""
  };

  // 1. Test DNS JSON (/resolve)
  const t1 = performance.now();
  try {
    const res = await fetch(`${actualResolveUrl}?name=example.com&type=A`, {
      headers: { Accept: "application/dns-json" },
      cache: "no-store"
    });
    state.jsonMs = Math.max(1, Math.round(performance.now() - t1));
    if (!res.ok) {
      state.jsonErr = `HTTP ${res.status}`;
    } else {
      const payload = await res.json();
      state.jsonOk = typeof payload.Status === "number";
      if (!state.jsonOk) {
        state.jsonErr = "invalid JSON";
      } else {
        lastDiagState = { kind: "result", payload, latencyMs: state.jsonMs };
        renderDiagState();
      }
    }
  } catch (err) {
    state.jsonErr = err && err.message ? err.message : "error";
  }

  // 2. Test RFC 8484 (/dns-query) using standard example.com IN A wire query
  const sampleB64 = "AAABAAABAAAAAAAAB2V4YW1wbGUDY29tAAABAAE";
  const t2 = performance.now();
  try {
    const res = await fetch(`${actualDohUrl}?dns=${sampleB64}`, {
      headers: { Accept: "application/dns-message" },
      cache: "no-store"
    });
    state.wireMs = Math.max(1, Math.round(performance.now() - t2));
    if (!res.ok) {
      state.wireErr = `HTTP ${res.status}`;
    } else {
      const buf = await res.arrayBuffer();
      const ct = String(res.headers.get("content-type") || "");
      state.wireOk = ct.includes("application/dns-message") && buf.byteLength >= 12;
      if (!state.wireOk) state.wireErr = "invalid wire response";
    }
  } catch (err) {
    state.wireErr = err && err.message ? err.message : "error";
  }

  lastSelfTestState = state;
  renderSelfTest();
  setBusy(diagSelfTestBtn, false);
};

// Platform tabs
const activatePlatformTab = (platform, focusTab = false) => {
  for (const tab of platformTabs) {
    const selected = tab.dataset.platform === platform;
    tab.setAttribute("aria-selected", selected ? "true" : "false");
    tab.setAttribute("tabindex", selected ? "0" : "-1");
    if (selected) {
      if (typeof tab.scrollIntoView === "function") {
        tab.scrollIntoView({ inline: "nearest", block: "nearest" });
      }
      if (focusTab) tab.focus();
    }
  }
  for (const panel of platformPanels) {
    panel.hidden = panel.id !== `panel-${platform}`;
  }
};

for (let i = 0; i < platformTabs.length; i += 1) {
  const tab = platformTabs[i];
  tab.addEventListener("click", () => activatePlatformTab(tab.dataset.platform, false));
  tab.addEventListener("keydown", (event) => {
    let nextIdx = -1;
    if (event.key === "ArrowRight") nextIdx = (i + 1) % platformTabs.length;
    else if (event.key === "ArrowLeft") nextIdx = (i - 1 + platformTabs.length) % platformTabs.length;
    else if (event.key === "Home") nextIdx = 0;
    else if (event.key === "End") nextIdx = platformTabs.length - 1;
    if (nextIdx >= 0) {
      event.preventDefault();
      activatePlatformTab(platformTabs[nextIdx].dataset.platform, true);
    }
  });
}

// Snippet copy buttons
for (const btn of document.querySelectorAll(".doh-snippet-copy")) {
  btn.addEventListener("click", async () => {
    const targetId = btn.getAttribute("data-copy-target");
    const target = targetId ? document.getElementById(targetId) : null;
    if (!target) return;
    const copied = await copyText(target.textContent || "");
    if (copied) {
      btn.textContent = t("copied_short");
      setTimeout(() => {
        btn.textContent = t("copy_cmd");
      }, 1800);
    }
  });
}

// Endpoint copy button with transient visual feedback & auto-reset
if (copyButton) {
  copyButton.addEventListener("click", async () => {
    setBusy(copyButton, true);
    try {
      const copied = await copyText(currentDohUrl());
      if (copyResetTimer) {
        clearTimeout(copyResetTimer);
        copyResetTimer = null;
      }
      if (copied) {
        copyButton.dataset.copied = "true";
        if (copyLabel) copyLabel.textContent = t("copied_short");
        showStatus("copy_ok", "success");
        copyResetTimer = setTimeout(clearCopyFeedback, 3000);
      } else {
        selectUrl();
        delete copyButton.dataset.copied;
        if (copyLabel) copyLabel.textContent = t("copy_url");
        showStatus("copy_fail", "error");
        copyResetTimer = setTimeout(clearCopyFeedback, 5000);
      }
    } catch (_error) {
      selectUrl();
      showStatus("copy_fail", "error");
    } finally {
      setBusy(copyButton, false);
    }
  });
}

if (urlNode) {
  urlNode.addEventListener("click", selectUrl);
}

if (previewHttpsBtn) {
  previewHttpsBtn.addEventListener("click", () => {
    previewHttps = !previewHttps;
    syncEndpointUI();
  });
}

if (qrOpenBtn) {
  qrOpenBtn.addEventListener("click", openQRDialog);
}
if (qrCloseBtn) {
  qrCloseBtn.addEventListener("click", closeQRDialog);
}
if (qrCloseX) {
  qrCloseX.addEventListener("click", closeQRDialog);
}
if (qrCopyBtn) {
  qrCopyBtn.addEventListener("click", async () => {
    const ok = await copyText(currentDohUrl());
    if (ok) {
      qrCopyBtn.textContent = t("copied_short");
      setTimeout(() => {
        qrCopyBtn.textContent = t("copy_url");
      }, 1800);
    }
  });
}
if (qrDialog) {
  qrDialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    closeQRDialog();
  });
  qrDialog.addEventListener("click", (event) => {
    if (event.target === qrDialog) closeQRDialog();
  });
}

// Diagnostics events
if (diagForm) {
  diagForm.addEventListener("submit", (event) => {
    event.preventDefault();
    runDiagLookup(diagDomain ? diagDomain.value : "", diagType ? diagType.value : "A");
  });
}

if (diagDomain) {
  diagDomain.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      diagDomain.value = "";
      lastDiagState = { kind: "idle" };
      renderDiagState();
    }
  });
}

for (const chip of document.querySelectorAll(".doh-chip")) {
  chip.addEventListener("click", () => {
    const domain = chip.getAttribute("data-diag-domain") || "example.com";
    const rrType = chip.getAttribute("data-diag-type") || "A";
    if (diagDomain) diagDomain.value = domain;
    if (diagType) diagType.value = rrType;
    runDiagLookup(domain, rrType);
  });
}

if (diagRetryBtn) {
  diagRetryBtn.addEventListener("click", () => {
    runDiagLookup(diagDomain ? diagDomain.value : "", diagType ? diagType.value : "A");
  });
}

if (diagSelfTestBtn) {
  diagSelfTestBtn.addEventListener("click", runEndpointSelfTest);
}

// Apple .mobileconfig download
if (downloadMobileconfigBtn) {
  downloadMobileconfigBtn.addEventListener("click", () => {
    const name = appleProfileName ? appleProfileName.value : "DoH Encrypted DNS";
    const xml = buildMobileConfig(name, httpsPreviewDohUrl);
    const blob = new Blob([xml], { type: "application/x-apple-aspen-config;charset=utf-8" });
    const objectUrl = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = objectUrl;
    const hostSlug = (window.location.hostname || "doh").replace(/[^a-zA-Z0-9.-]/g, "-");
    link.download = `${hostSlug}-doh.mobileconfig`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
  });
}

// Dynamic i18n sync
const syncDynamicCopy = () => {
  syncEndpointUI();
  if (copyLabel) {
    copyLabel.textContent = copyButton && copyButton.dataset.copied === "true" ? t("copied_short") : t("copy_url");
  }
  if (lastStatusKey && statusNode && !statusNode.hidden) {
    statusNode.textContent = t(lastStatusKey);
  }
  renderDiagState();
  renderSelfTest();
};

syncDynamicCopy();
if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(syncDynamicCopy);
}

// Expose pure helpers for deterministic testing without polluting external APIs.
window.__DOH_DEBUG__ = {
  buildMobileConfig,
  escapeXml,
  qrToSVG: QR.toSVG
};
