/* DoH endpoint, online DNS diagnostics & multi-platform setup page.
   Zero external requests; strict CSP compliant. Theme resolution, i18n, and
   clipboard helpers come from the shared ui-kit. */

const i18n = window.NREUI && window.NREUI.i18n;
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["DNS over HTTPS", "DNS over HTTPS"],
    theme_toggle: ["切换深浅色", "Toggle light/dark theme"],
    endpoint_title: ["DoH 地址", "DoH URL"],
    http_warn_body: ["当前使用明文 HTTP，配置设备前请先启用 HTTPS。", "This page uses HTTP. Enable HTTPS before configuring a device."],
    preview_https: ["预览 HTTPS 地址", "Preview HTTPS URL"],
    show_actual_url: ["显示实际地址", "Show current URL"],
    copy_url: ["复制地址", "Copy URL"],
    copied_short: ["已复制", "Copied"],
    show_qr: ["二维码", "QR Code"],
    click_select: ["点击全选", "Click to select all"],
    copy_ok: ["已复制地址。", "Endpoint URL copied."],
    copy_fail: ["复制失败，请手动选择地址。", "Copy failed. Please select and copy the URL manually."],
    diag_title: ["DNS 查询", "DNS lookup"],
    diag_status_loading: ["查询中…", "Querying…"],
    diag_domain_label: ["查询域名", "Domain name"],
    diag_ptr_label: ["IP 地址或反向域名", "IP address or reverse name"],
    diag_ptr_placeholder: ["输入 IP 地址或反向域名", "Enter an IP address or reverse name"],
    diag_invalid_ptr: ["请输入有效的 IPv4、IPv6 地址或反向域名。", "Enter a valid IPv4 or IPv6 address or reverse name."],
    diag_partial: ["部分完成", "Partial results"],
    diag_one_answer: ["{domain} · {type} · 1 条记录", "{domain} · {type} · 1 answer"],
    diag_retry_type: ["重试 {type}", "Retry {type}"],
    diag_domain_placeholder: ["输入域名，例如 example.com", "Enter a domain, e.g. example.com"],
    diag_type_label: ["记录类型", "Record type"],
    diag_query_btn: ["查询", "Look up"],
    diag_self_test_btn: ["测试连接", "Test connection"],
    diag_retry: ["重试", "Retry"],
    diag_no_records_title: ["没有此类型的记录", "No records of this type"],
    diag_invalid_domain: ["请输入域名，例如 example.com。", "Enter a domain name such as example.com."],
    diag_timeout: ["查询超时，请稍后重试。", "The request timed out. Try again."],
    diag_http_err: ["服务端返回 HTTP {code}", "Server returned HTTP {code}"],
    diag_meta_summary: ["{domain} · {type} · {count} 条记录", "{domain} · {type} · {count} answers"],
    diag_authority_tag: ["权威段", "Authority"],
    diag_raw_json: ["原始响应", "Raw response"],
    diag_copy_value: ["复制", "Copy"],
    col_name: ["名称", "Name"],
    col_type: ["类型", "Type"],
    col_ttl: ["TTL", "TTL"],
    col_data: ["解析数据", "Data"],
    col_action: ["操作", "Action"],
    guides_title: ["设备设置", "Device setup"],
    guides_tabs_aria: ["客户端平台", "Client platforms"],
    tab_apple: ["Apple", "Apple"],
    apple_profile_title: ["加密 DNS 描述文件", "Encrypted DNS profile"],
    apple_profile_desc: ["在本机生成，适用于 iPhone、iPad 和 Mac。", "Generated locally for iPhone, iPad and Mac."],
    apple_profile_label: ["描述文件名称", "Profile display name"],
    apple_profile_placeholder: ["描述文件名称", "Profile display name"],
    apple_download_btn: ["下载 .mobileconfig", "Download .mobileconfig"],
    apple_step1_title: ["iPhone / iPad", "iPhone / iPad"],
    apple_step1_body: ["用 Safari 下载后，打开「设置 → 已下载描述文件」，核对地址后安装。", "Download in Safari. Go to Settings → Profile Downloaded, check the URL and install."],
    apple_step2_title: ["Mac", "Mac"],
    apple_step2_body: ["打开下载的文件，在「系统设置 → 通用 → 设备管理」中核对并安装。", "Open the file, then review and install it in System Settings → General → Device Management."],
    win_step1_title: ["网络设置", "Network settings"],
    step_win11: ["打开「设置 → 网络和 Internet」，选择当前网络，编辑 DNS 服务器。填入服务的 IP，开启 DoH 后选择手动模板并粘贴 HTTPS 地址。", "Open Settings → Network & internet. Edit DNS for the active adapter, enter the server IP, turn on DoH and paste the HTTPS URL as a manual template."],
    win_step2_title: ["PowerShell（管理员）", "Administrator PowerShell"],
    win_step2_body: ["用服务器 IP 替换占位符。注册 HTTPS 模板后，仍需在网卡中选择该 DNS 服务器。", "Replace the placeholder with your server IP. This registers the HTTPS template. Select that DNS server on your adapter."],
    step_browser: ["在设置中搜索「安全 DNS」，启用后选择自定义，粘贴完整 HTTPS 地址。", "Search Settings for “secure DNS”. Turn it on, choose Custom and paste the full HTTPS URL."],
    step_firefox: ["打开「设置 → 隐私与安全 → 基于 HTTPS 的 DNS」，选增强或最高保护，自定义提供商并粘贴地址。", "In Settings → Privacy & Security → DNS over HTTPS, select Increased or Max Protection, then Custom and paste the URL."],
    android_notice_title: ["使用支持 DoH 的客户端", "Use a DoH client"],
    android_notice_body: ["系统「私人 DNS」只接受主机名，无法填入完整 DoH 地址。请在下方客户端中设置。", "Android Private DNS accepts a hostname. Use one of these apps for a full DoH URL."],
    android_step1: ["在 DNS 设置中选择自定义 DNS over HTTPS 服务器，粘贴地址并启用。", "Choose a custom DNS over HTTPS server in DNS settings, paste the URL and enable it."],
    android_step2: ["打开「DNS 保护 → DNS 服务器」，添加自定义服务器并保存地址。", "Open DNS Protection → DNS Server, add a custom server and save the URL."],
    cli_json_title: ["curl（DNS JSON /resolve）", "curl (DNS JSON /resolve)"],
    cli_rfc_title: ["curl（RFC 8484 二进制查询）", "curl (RFC 8484 binary wire query)"],
    copy_cmd: ["复制命令", "Copy command"],
    help_summary: ["关于安全 DNS", "About secure DNS"],
    help_intro: ["浏览器设置仅影响该浏览器，系统配置可供其他应用使用。仅使用支持完整 HTTPS 地址的 DoH 设置。", "Browser settings apply to that browser. Other apps can use the system profile. Choose a DoH setting that accepts a full HTTPS URL."],
    help_note: ["测试连接会向当前入口查询 example.com 的 A 记录。二维码和配置文件在本机生成，最近查询仅保留在本页。", "The connection test queries example.com A on the current server. QR codes and profiles are generated locally. Recent lookups are kept only on this page."],
    qr_dialog_title: ["DoH 地址", "DoH URL"],
    qr_dialog_desc: ["用手机或 DNS 客户端扫码。", "Scan with your phone or DNS app."],
    qr_img_label: ["DoH 端点二维码", "DoH endpoint QR code"],
    qr_too_long: ["当前 DoH 地址过长，无法生成二维码，请直接点击下方按钮复制地址。", "This DoH URL is too long to encode as a QR code. Copy the URL directly using the button below."],
    close: ["关闭", "Close"],
    preview_warn: ["仅预览 HTTPS 地址。测试和查询仍使用当前 HTTP 连接。", "HTTPS preview only. Tests and lookups still use the current HTTP connection."],
    diag_recent: ["最近", "Recent"],
    diag_forget: ["清除", "Clear"],
    diag_network: ["连接中断，请检查网络后重试。", "Connection lost. Check your network and try again."],
    diag_invalid_reply: ["未收到匹配的 DNS 响应。", "No matching DNS response received."],
    diag_too_large: ["响应过大，请指定更具体的记录类型。", "Response too large. Try a more specific record type."],
    diag_copy_all: ["复制全部结果", "Copy all answers"],
    diag_nxdomain: ["域名不存在", "Domain not found"],
    diag_nxdomain_desc: ["请检查域名拼写或本地拦截规则。", "Check the spelling or local blocking rules."],
    diag_no_data_desc: ["可切换记录类型再次查询。", "Try a different record type."],
    diag_rcode: ["解析器返回 {status}", "Resolver returned {status}"],
    diag_rcode_desc: ["请检查上游状态和解析规则。", "Check your upstream resolver and DNS rules."],
    diag_truncated: ["响应不完整", "Truncated reply"],
    diag_pages: ["查询结果分页", "DNS result pages"],
    diag_prev: ["上一页", "Previous"],
    diag_next: ["下一页", "Next"],
    diag_copy_fail: ["复制失败", "Copy failed"],
    diag_cancel: ["取消", "Cancel"],
    diag_cancel_test: ["取消测试", "Cancel test"],
    diag_slow: ["仍在等待解析…", "Waiting for DNS…"],
    diag_testing: ["连接中…", "Connecting…"],
    diag_test_ok: ["通过 · {ms} ms", "Passed · {ms} ms"],
    diag_test_http: ["仅测试 HTTP", "HTTP only"],
    diag_test_missing: ["未返回 A 记录", "No A record returned"],
    tab_browsers: ["浏览器", "Browsers"],
    profile_preview: ["文件使用未验证的 HTTPS 地址，请先确认服务可用。", "The profile uses an unverified HTTPS URL. Check it before installing."]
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
const httpMessage = document.querySelector("#http-message");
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
  35: "NAPTR",
  43: "DS",
  44: "SSHFP",
  46: "RRSIG",
  47: "NSEC",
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
  previewHttpsBtn.setAttribute("aria-pressed", String(previewHttps));
  httpMessage.textContent = t(previewHttps ? "preview_warn" : "http_warn_body");
  document.querySelector("#profile-preview").hidden = !isPlainHttp;
  syncCommandSnippets();
  if (qrDialog && qrDialog.open) {
    renderQRCode(url);
  }
};

// Endpoint paths can contain shell metacharacters. Keep the whole URL a
// single literal argument even when the page is mounted under a subpath.
const shellArg = (value) => "'" + value.replaceAll("'", "'\\''") + "'";
const psArg = (value) => "'" + value.replaceAll("'", "''") + "'";

const syncCommandSnippets = () => {
  const doh = currentDohUrl();
  const resolveUrl = currentResolveUrl();
  const winCmd = document.querySelector("#win-ps-cmd");
  const cliJson = document.querySelector("#cli-curl-json");
  const cliRfc = document.querySelector("#cli-curl-rfc");
  const cliDoggo = document.querySelector("#cli-doggo");


  if (winCmd) {
    winCmd.textContent =
      `Add-DnsClientDohServerAddress -ServerAddress "<DOH_SERVER_IP>" \`\n` +
      `  -DohTemplate ${psArg(httpsPreviewDohUrl)} -AllowFallbackToUdp $false -AutoUpgrade $true`;
  }
  if (cliJson) {
    cliJson.textContent = `curl -fsS ${shellArg(resolveUrl + "?name=example.com&type=A")} | jq .`;
  }
  if (cliRfc) {
    // Minimal RFC 8484 GET query for example.com IN A (ID=0x0000, RD=1)
    cliRfc.textContent = `curl -fsS -H "accept: application/dns-message" ${shellArg(doh + "?dns=" + sampleQuery)} | wc -c`;
  }
  if (cliDoggo) {
    cliDoggo.textContent = `doggo example.com A ${shellArg("@" + httpsPreviewDohUrl)}`;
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
  const cleanName = String(displayName || "").replace(/[\u0000-\u001f\u007f]/g, "").trim() || "DoH Encrypted DNS";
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

// Each lookup and connection test has its own cancellation scope. The UI
// deadline includes both trips across the network as well as the server's
// configurable DNS budget (up to 10 seconds).
const requestDeadline = 20000;
const pageSize = 25;
const sampleQuery = "AAABAAABAAAAAAAAB2V4YW1wbGUDY29tAAABAAE";
const diagCancel = document.querySelector("#diag-cancel");
const diagCopyAll = document.querySelector("#diag-copy-all");
const diagRaw = document.querySelector("#diag-raw-details");
const diagRecent = document.querySelector("#diag-recent");
const diagPages = document.querySelector("#diag-pages");
const diagNext = document.querySelector("#diag-next");
const diagPrev = document.querySelector("#diag-prev");
let lookupController = null;
let testController = null;
let historyItems = [];

class QueryError extends Error {
  constructor(key, params) {
    super(key);
    this.key = key;
    this.params = params;
  }
}

const explainFailure = (error) => {
  if (error instanceof QueryError) return t(error.key, error.params);
  return t(error?.name === "AbortError" ? "diag_timeout" : "diag_network");
};

const readResponse = async (url, mediaType, maxBytes, signal) => {
  const response = await fetch(url, {
    headers: { Accept: mediaType },
    cache: "no-store",
    mode: "same-origin",
    redirect: "error",
    signal
  });
  const fail = (error) => {
    response.body?.cancel().catch(() => {});
    throw error;
  };
  if (!response.ok) fail(new QueryError("diag_http_err", { code: response.status }));
  const type = (response.headers.get("content-type") || "").split(";")[0].trim().toLowerCase();
  if (type !== mediaType && !(mediaType === "application/dns-json" && type === "application/json")) {
    fail(new QueryError("diag_invalid_reply"));
  }
  if (Number(response.headers.get("content-length")) > maxBytes) fail(new QueryError("diag_too_large"));
  if (!response.body) throw new QueryError("diag_invalid_reply");
  // Bound decoded bytes too, including compressed and chunked responses.
  const reader = response.body.getReader();
  let bytes = new Uint8Array(1024);
  let length = 0;
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) break;
      if (value.byteLength > maxBytes - length) {
        reader.cancel().catch(() => {});
        throw new QueryError("diag_too_large");
      }
      if (length + value.byteLength > bytes.byteLength) {
        const next = new Uint8Array(Math.min(maxBytes, Math.max(length + value.byteLength, bytes.byteLength * 2)));
        next.set(bytes);
        bytes = next;
      }
      bytes.set(value, length);
      length += value.byteLength;
    }
  } finally {
    reader.releaseLock();
  }
  return bytes.subarray(0, length);
};

const normalizeDomain = (value) => {
  let name = value.trim().toLowerCase().replace(/\.$/, "");
  if (/[^\x00-\x7f]/.test(name)) {
    if (!/^[\p{L}\p{M}\p{N}_.-]+$/u.test(name)) return "";
    try {
      name = new URL("https://" + name).hostname;
    } catch {
      return "";
    }
  }
  return name.length <= 253 && name.split(".").every((label) => /^[a-z0-9_-]{1,63}$/.test(label)) ? name : "";
};

// PTR lookups take an owner name on the wire. Accept a literal address
// here, keeping credentials, paths and zone IDs out of the DNS request.
const reverseName = (value) => {
  if (/^\d+(?:\.\d+){3}$/.test(value)) {
    const octets = value.split(".");
    if (!octets.every((part) => String(Number(part)) === part && Number(part) <= 255)) return "";
    return octets.reverse().join(".") + ".in-addr.arpa";
  }
  if (!value.includes(":")) return normalizeDomain(value);
  const host = value.replace(/^\[([0-9a-f:.]+)\]$/, "$1");
  if (!/^[0-9a-f:.]+$/.test(host)) return "";
  try {
    const ip = new URL("https://[" + host + "]").hostname.slice(1, -1);
    const [left, right] = ip.split("::").map((part) => part ? part.split(":") : []);
    const words = right ? [...left, ...Array(8 - left.length - right.length).fill("0"), ...right] : left;
    return words.map((word) => word.padStart(4, "0")).join("").split("").reverse().join(".") + ".ip6.arpa";
  } catch {
    return "";
  }
};

const queryJSON = async (domain, rrType, signal) => {
  const params = new URLSearchParams({ name: domain, type: rrType });
  const bytes = await readResponse(actualResolveUrl + "?" + params, "application/dns-json", 1 << 20, signal);
  let payload;
  try {
    payload = JSON.parse(new TextDecoder("utf-8", { fatal: true }).decode(bytes));
  } catch {
    throw new QueryError("diag_invalid_reply");
  }
  const question = payload?.Question?.[0];
  if (!Number.isInteger(payload?.Status) || payload.Status < 0 || payload.Status > 4095 ||
      !Array.isArray(payload.Question) || payload.Question.length !== 1 ||
      typeof question?.name !== "string" || normalizeDomain(question.name) !== domain ||
      RRTYPE_NAMES[question.type] !== rrType) {
    throw new QueryError("diag_invalid_reply");
  }
  const validRecord = (row) => typeof row?.name === "string" && typeof row.data === "string" &&
    Number.isInteger(row.type) && Number.isInteger(row.TTL) && row.TTL >= 0;
  for (const section of [payload.Answer, payload.Authority]) {
    if (section === undefined) continue;
    if (!Array.isArray(section) || !section.every(validRecord)) throw new QueryError("diag_invalid_reply");
  }
  return payload;
};

const requireAnswer = (status, truncated, hasA) => {
  if (truncated) throw new QueryError("diag_truncated");
  if (status !== 0) throw new QueryError("diag_rcode", { status: RCODE_NAMES[status] || status });
  if (!hasA) throw new QueryError("diag_test_missing");
};

// The fixed wire probe asks for example.com IN A with ID zero. A header
// alone, an echoed request or an unrelated DNS response is not a pass.
const testWire = async (signal) => {
  const bytes = await readResponse(actualDohUrl + "?dns=" + sampleQuery, "application/dns-message", 65535, signal);
  const invalid = () => { throw new QueryError("diag_invalid_reply"); };
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const word = (pos) => {
    if (pos + 2 > bytes.length) invalid();
    return view.getUint16(pos);
  };
  if (word(0) !== 0 || (word(2) & 0xf800) !== 0x8000 || word(4) !== 1) invalid();
  const question = atob(sampleQuery + "=");
  for (let i = 12; i < question.length; i++) {
    if (bytes[i] !== question.charCodeAt(i)) invalid();
  }
  const answerCount = word(6);
  const total = answerCount + word(8) + word(10);
  let pos = question.length;
  let hasA = false;
  for (let record = 0; record < total; record++) {
    const start = pos;
    while (true) {
      if (pos >= bytes.length || pos - start > 254) invalid();
      const label = bytes[pos++];
      if (label === 0) break;
      if ((label & 0xc0) === 0xc0) {
        const ref = word(pos - 1) & 0x3fff;
        if (ref < 12 || ref >= start) invalid();
        pos++;
        break;
      }
      if (label > 63) invalid();
      pos += label;
    }
    const dataSize = word(pos + 8);
    if (record < answerCount && word(pos) === 1 && word(pos + 2) === 1 && dataSize === 4) hasA = true;
    pos += 10 + dataSize;
    if (pos > bytes.length) invalid();
  }
  if (pos !== bytes.length) invalid();
  requireAnswer(bytes[3] & 15, Boolean(bytes[2] & 2), hasA);
};

const renderSelfTest = () => {
  diagSelfTestBtn.textContent = t(testController ? "diag_cancel_test" : "diag_self_test_btn");
  diagSelfTestBox.hidden = !lastSelfTestState;
  diagSelfTestBox.replaceChildren();
  if (!lastSelfTestState) return;
  if (isPlainHttp) {
    const note = document.createElement("span");
    note.textContent = t("diag_test_http");
    diagSelfTestBox.append(note);
  }
  for (const [type, result] of Object.entries(lastSelfTestState)) {
    const item = document.createElement("span");
    item.className = "doh-selftest__item";
    item.dataset.state = !result ? "loading" : result.error ? "error" : "success";
    const label = type === "json" ? "DNS JSON" : "RFC 8484";
    const message = !result ? t("diag_testing") : result.error ? explainFailure(result.error) : t("diag_test_ok", result);
    item.textContent = label + " · " + message;
    diagSelfTestBox.append(item);
  }
};

const elapsed = (start) => Math.max(1, Math.round(performance.now() - start));

const runEndpointSelfTest = async () => {
  if (testController) {
    testController.abort();
    testController = null;
    lastSelfTestState = null;
    renderSelfTest();
    return;
  }
  const controller = new AbortController();
  testController = controller;
  lastSelfTestState = { wire: null, json: null };
  renderSelfTest();
  const timer = setTimeout(() => controller.abort(), requestDeadline);
  const probe = async (key, check) => {
    const start = performance.now();
    let result;
    try {
      await check(controller.signal);
      result = { ms: elapsed(start) };
    } catch (error) {
      result = { error };
    }
    if (testController !== controller) return;
    lastSelfTestState[key] = result;
    renderSelfTest();
  };
  try {
    await Promise.all([
      probe("wire", testWire),
      probe("json", async (signal) => {
        const payload = await queryJSON("example.com", "A", signal);
        requireAnswer(payload.Status, payload.TC, payload.Answer?.some((record) => record.type === 1 && record.data));
      })
    ]);
  } finally {
    clearTimeout(timer);
    if (testController === controller) {
      testController = null;
      renderSelfTest();
    }
  }
};

const copyResult = async (button, value, label) => {
  const ok = await copyText(value).catch(() => false);
  if (!button.isConnected) return;
  button.textContent = t(ok ? "copied_short" : "diag_copy_fail");
  setTimeout(() => { button.textContent = t(label); }, 1800);
};

const renderRows = () => {
  const { payload, page } = lastDiagState;
  const answers = payload.Answer || [];
  const authorities = payload.Authority || [];
  const count = answers.length + authorities.length;
  const start = page * pageSize;
  const end = Math.min(count, start + pageSize);
  const fragment = document.createDocumentFragment();
  for (let index = start; index < end; index++) {
    const authority = index >= answers.length;
    const rec = authority ? authorities[index - answers.length] : answers[index];
    const row = document.createElement("tr");
    const cell = (value, className = "") => {
      const td = row.insertCell();
      td.className = className;
      td.textContent = value;
      return td;
    };
    cell(rec.name + (authority ? " · " + t("diag_authority_tag") : ""), "ui-table__mono");
    cell(RRTYPE_NAMES[rec.type] || "TYPE" + rec.type);
    cell(rec.TTL + " s", "ui-table__num");
    cell(rec.data, "ui-table__mono");
    const copy = document.createElement("button");
    copy.type = "button";
    copy.className = "ui-btn ui-btn--ghost ui-btn--sm";
    copy.textContent = t("diag_copy_value");
    copy.addEventListener("click", () => copyResult(copy, rec.data, "diag_copy_value"));
    cell("", "ui-table__actions").append(copy);
    fragment.append(row);
  }
  diagTbody.replaceChildren(fragment);
  document.querySelector("#diag-table-wrap").hidden = count === 0;
  diagPages.hidden = count <= pageSize;
  diagPrev.disabled = start === 0;
  diagNext.disabled = end === count;
  document.querySelector("#diag-range").textContent = (start + 1) + "–" + end + " / " + count;
};

const renderRaw = () => {
  const { payload, parts } = lastDiagState;
  if (!diagRaw.open || !payload) {
    diagRawPre.textContent = "";
    return;
  }
  // Show the actual replies, never the merged table as a DNS response.
  const raw = parts ? Object.fromEntries(Object.entries(parts)
    .filter(([, part]) => part?.payload).map(([type, part]) => [type, part.payload])) : payload;
  diagRawPre.textContent = JSON.stringify(raw, null, 2);
};

const renderDiagState = () => {
  const { kind, payload, latencyMs, error, domain, rrType, slow, parts, failedType } = lastDiagState;
  const loading = kind === "loading";
  const ptr = diagType.value === "PTR";
  diagDomain.placeholder = t(ptr ? "diag_ptr_placeholder" : "diag_domain_placeholder");
  document.querySelector('label[for="diag-domain"]').textContent = t(ptr ? "diag_ptr_label" : "diag_domain_label");
  diagSubmit.hidden = loading;
  diagCancel.hidden = !loading;
  diagForm.setAttribute("aria-busy", String(loading));
  diagStatusBadge.hidden = !loading && !payload;
  diagLatency.hidden = !payload || !!parts;
  diagErrorBox.hidden = !error;
  diagResults.hidden = !payload;
  const invalid = error?.key === "diag_invalid_domain" || error?.key === "diag_invalid_ptr";
  diagDomain.setAttribute("aria-invalid", String(invalid));
  if (loading) {
    diagStatusBadge.className = "";
    diagStatusBadge.textContent = t(slow ? "diag_slow" : "diag_status_loading");
  }
  if (error) {
    diagErrorText.textContent = parts
      ? Object.entries(parts).filter(([, part]) => part?.error)
        .map(([type, part]) => type + " · " + explainFailure(part.error)).join("  ")
      : explainFailure(error);
    diagRetryBtn.hidden = invalid || loading;
    diagRetryBtn.textContent = failedType ? t("diag_retry_type", { type: failedType }) : t("diag_retry");
  }
  if (!payload) {
    diagTbody.replaceChildren();
    diagRaw.open = false;
    diagRawPre.textContent = "";
    return;
  }
  const status = payload.Status;
  const answerCount = payload.Answer?.length || 0;
  const name = RCODE_NAMES[status] || "RCODE " + status;
  const variant = payload.TC || status === 3 ? "warning" : status === 0 ? "success" : "danger";
  diagStatusBadge.className = "ui-badge ui-badge--" + variant;
  diagStatusBadge.textContent = payload.TC ? t("diag_truncated") : name;
  diagLatency.textContent = parts ? "" : latencyMs + " ms";
  if (parts) {
    const counts = Object.entries(parts).map(([type, part]) => {
      if (!part) return type + " · " + t(slow ? "diag_slow" : "diag_status_loading");
      if (part.error) return null;
      const code = part.payload.Status;
      const status = part.payload.TC ? t("diag_truncated") : code ? RCODE_NAMES[code] || "RCODE " + code : part.payload.Answer?.length || 0;
      const suffix = typeof status === "number" && status > 0 ? "" : " (" + status + ")";
      return type + suffix + "\u00a0" + part.ms + "\u00a0ms";
    });
    diagMeta.textContent = [domain, ...counts].filter(Boolean).join(" · ");
    if (loading || error || parts.A?.payload?.Status !== parts.AAAA?.payload?.Status) {
      diagStatusBadge.className = "";
      diagStatusBadge.textContent = t(loading ? "diag_status_loading" : "diag_partial");
    }
  } else {
    diagMeta.textContent = t(answerCount === 1 ? "diag_one_answer" : "diag_meta_summary", { domain, type: rrType, count: answerCount });
  }
  diagCopyAll.hidden = answerCount < 2;
  diagEmpty.hidden = loading || !!error || (status === 0 && answerCount > 0);
  if (!diagEmpty.hidden) {
    const titleKey = status === 3 ? "diag_nxdomain" : status === 0 ? "diag_no_records_title" : "diag_rcode";
    const hintKey = status === 3 ? "diag_nxdomain_desc" : status === 0 ? "diag_no_data_desc" : "diag_rcode_desc";
    diagEmptyTitle.textContent = t(titleKey, { status: name });
    diagEmptyDesc.textContent = t(hintKey);
  }
  renderRows();
  renderRaw();
};

const renderRecent = () => {
  const items = historyItems.filter((item) => item.domain !== lastDiagState.domain || item.rrType !== lastDiagState.rrType);
  document.querySelector("#diag-history").hidden = !items.length;
  diagRecent.replaceChildren();
  for (const { domain, rrType } of items) {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "ui-btn ui-btn--ghost ui-btn--sm";
    button.textContent = domain + " · " + rrType;
    button.title = button.textContent;
    button.addEventListener("click", () => {
      diagDomain.value = domain;
      diagType.value = rrType;
      diagDomain.focus();
      runDiagLookup(domain, rrType);
    });
    diagRecent.append(button);
  }
};

const resetLookup = () => {
  lookupController?.abort();
  lookupController = null;
  lastDiagState = { kind: "idle" };
  renderDiagState();
  renderRecent();
};

// Keep the first family visible while the other is pending. A retry
// replaces only failed responses and never reissues the successful lookup.
const lookupAddresses = async (state, queryName, controller, retained) => {
  const parts = state.parts = { A: retained?.A || null, AAAA: retained?.AAAA || null };
  const update = () => {
    const entries = Object.entries(parts);
    const ready = entries.filter(([, item]) => item?.payload);
    const failures = entries.filter(([, item]) => item?.error);
    state.failedType = failures.length === 1 ? failures[0][0] : "";
    state.error = failures[0]?.[1].error;
    if (ready.length) {
      const replies = ready.map(([, item]) => item.payload);
      state.payload = {
        Status: replies.some((reply) => reply.Status === 0) ? 0 : replies[0].Status,
        TC: replies.some((reply) => reply.TC),
        Answer: replies.flatMap((reply) => reply.Answer || []),
        Authority: replies.flatMap((reply) => reply.Authority || [])
      };
    }
    if (entries.every(([, item]) => item)) state.kind = state.payload ? "result" : "error";
    renderDiagState();
  };
  if (retained) update();
  await Promise.all(Object.keys(parts).map(async (type) => {
    if (parts[type]) return;
    const start = performance.now();
    try {
      const payload = await queryJSON(queryName, type, controller.signal);
      const status = payload.Status;
      const error = payload.TC ? new QueryError("diag_truncated")
        : status !== 0 && status !== 3 ? new QueryError("diag_rcode", { status: RCODE_NAMES[status] || status }) : null;
      parts[type] = { payload, ms: elapsed(start), error };
    } catch (error) {
      parts[type] = { error };
    }
    if (lookupController === controller) update();
  }));
};

const runDiagLookup = async (domainRaw, rrType, retry = false) => {
  const ptr = rrType === "PTR";
  const domain = ptr ? domainRaw.trim().toLowerCase() : normalizeDomain(domainRaw);
  const queryName = ptr ? reverseName(domain) : domain;
  if (lookupController && lastDiagState.domain === domain && lastDiagState.rrType === rrType) return;
  lookupController?.abort();
  if (!queryName) {
    lookupController = null;
    lastDiagState = { kind: "error", error: new QueryError(ptr ? "diag_invalid_ptr" : "diag_invalid_domain") };
    renderDiagState();
    diagDomain.focus();
    return;
  }
  const controller = new AbortController();
  lookupController = controller;
  const previous = retry && lastDiagState.domain === domain && lastDiagState.rrType === rrType ? lastDiagState.parts : null;
  const state = lastDiagState = { kind: "loading", domain, rrType, page: 0 };
  renderDiagState();
  renderRecent();
  if (document.activeElement === document.body) diagDomain.focus({ preventScroll: true });
  const start = performance.now();
  const timeout = setTimeout(() => controller.abort(), requestDeadline);
  const waiting = setTimeout(() => {
    if (lookupController === controller) {
      lastDiagState.slow = true;
      renderDiagState();
    }
  }, 2000);
  try {
    if (rrType === "A+AAAA") {
      const retained = previous && Object.fromEntries(Object.entries(previous).filter(([, part]) => part?.payload && !part.error));
      await lookupAddresses(state, queryName, controller, retained);
    } else {
      const payload = await queryJSON(queryName, rrType, controller.signal);
      Object.assign(state, { kind: "result", payload, latencyMs: elapsed(start) });
    }
    if (lookupController !== controller || !state.payload) return;
    historyItems = historyItems.filter((item) => item.domain !== domain || item.rrType !== rrType);
    historyItems.unshift({ domain, rrType });
    historyItems.length = Math.min(historyItems.length, 5);
  } catch (error) {
    if (lookupController === controller) lastDiagState = { kind: "error", error, domain, rrType };
  } finally {
    clearTimeout(timeout);
    clearTimeout(waiting);
    if (lookupController === controller) {
      lookupController = null;
      renderDiagState();
      renderRecent();
    }
  }
};

// Platform tabs
const activatePlatformTab = (platform, focusTab = false, reveal = true) => {
  for (const tab of platformTabs) {
    const selected = tab.dataset.platform === platform;
    tab.setAttribute("aria-selected", selected ? "true" : "false");
    tab.setAttribute("tabindex", selected ? "0" : "-1");
    if (selected) {
      if (reveal && typeof tab.scrollIntoView === "function") {
        tab.scrollIntoView({ inline: "nearest", block: "nearest" });
      }
      if (focusTab) tab.focus();
    }
  }
  for (const panel of platformPanels) {
    panel.hidden = panel.id !== `panel-${platform}`;
  }
};

// Start with the local device's instructions without scrolling away from
// the endpoint. No device information is sent to the server or stored.
const platform = navigator.userAgentData?.platform || navigator.platform || "";
const setupTab = /Android/i.test(navigator.userAgent) ? "android"
  : /Win/i.test(platform) ? "windows"
  : /Mac|iPhone|iPad/i.test(platform) ? "apple"
  : /Linux/i.test(platform) ? "cli" : "browsers";
activatePlatformTab(setupTab, false, false);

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
      const url = currentDohUrl();
      const copied = await copyText(url);
      if (url !== currentDohUrl()) return;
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
    clearCopyFeedback();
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
diagForm.addEventListener("submit", (event) => {
  event.preventDefault();
  runDiagLookup(diagDomain.value, diagType.value);
});
diagDomain.addEventListener("input", () => {
  if (lastDiagState.kind !== "idle") resetLookup();
});
diagType.addEventListener("change", resetLookup);
diagForm.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && !event.isComposing) {
    event.preventDefault();
    if (!lookupController) diagDomain.value = "";
    resetLookup();
    diagDomain.focus();
  }
});
diagCancel.addEventListener("click", () => {
  resetLookup();
  diagDomain.focus();
});
diagRetryBtn.addEventListener("click", () => runDiagLookup(diagDomain.value, diagType.value, true));
diagSelfTestBtn.addEventListener("click", runEndpointSelfTest);
diagRaw.addEventListener("toggle", renderRaw);
diagCopyAll.addEventListener("click", () => {
  const values = lastDiagState.payload.Answer.map((record) => record.data).join("\n");
  copyResult(diagCopyAll, values, "diag_copy_all");
});
for (const [button, delta] of [[diagNext, 1], [diagPrev, -1]]) {
  button.addEventListener("click", () => {
    lastDiagState.page += delta;
    renderRows();
    if (button.disabled) (delta === 1 ? diagPrev : diagNext).focus();
  });
}
document.querySelector("#diag-forget").addEventListener("click", () => {
  historyItems = [];
  renderRecent();
  diagDomain.focus();
});
window.addEventListener("pagehide", () => {
  if (lookupController) resetLookup();
  if (testController) runEndpointSelfTest();
});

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
