"use strict";

const i18n = window.NREUI && window.NREUI.i18n;
const isEn = () => Boolean(i18n && typeof i18n.isEn === "function" && i18n.isEn());
const pick = (zh, en) => (isEn() ? en : zh);
if (i18n && typeof i18n.register === "function") {
  i18n.register({
    page_title: ["多 DNS 凭证中心 · Multi-DNS", "Multi-DNS Credential Hub"],
    eyebrow: ["多 DNS 凭证中心 · Multi-DNS", "Multi-DNS Credential Hub"],
    hero_title: ["域名凭证映射", "Domain Credential Mappings"],
    hero_lede: [
      "按域名后缀绑定 DNS 服务商（Cloudflare、国内与海外主流 DNS、通用 Webhook），查询时取最长匹配。凭证只在提交时写入 Vault，保存后不会回显。",
      "Bind DNS providers (Cloudflare, Aliyun, DNSPod, Tencent, Volcengine, Route 53, DigitalOcean, Hetzner, Porkbun, Webhook) by domain suffix using longest-match routing. Credentials are stored in Vault and never echoed back."
    ],
    add_mapping: ["新增映射", "Add Mapping"],
    loading: ["正在加载映射…", "Loading mappings..."],
    load_error_title: ["加载映射失败", "Failed to load mappings"],
    load_error_desc: ["请重试；如果持续失败，请检查宿主连接后刷新页面。", "Please retry. If the issue persists, check host connectivity and refresh."],
    retry: ["重试", "Retry"],
    unavailable_title: ["宿主资源能力不可用", "Host resource capability unavailable"],
    unavailable_desc: ["插件页面已加载；宿主资源能力尚不可用，Token 与 DNS 操作保持关闭。", "The plugin page loaded, but host resource capabilities are currently unavailable; token and DNS operations are disabled."],
    denied_title: ["无权访问", "Access Denied"],
    denied_desc: ["无权访问多 DNS 凭证映射，请求已被明确拒绝。", "You do not have permission to access Multi-DNS credential mappings."],
    filter_label: ["筛选映射", "Filter mappings"],
    filter_placeholder: ["筛选域名后缀或服务商", "Filter by domain suffix or provider"],
    refresh: ["刷新", "Refresh"],
    saved_mappings: ["已保存映射", "Saved Mappings"],
    saved_mappings_desc: ["按最长匹配生效；修改后缀或轮换凭证后立即生效。", "Longest suffix match applies immediately after suffix edits or credential rotation."],
    empty_title: ["还没有映射", "No mappings yet"],
    empty_desc: ["添加第一条域名后缀映射后，DNS 查询会使用对应服务商的凭证。", "Add your first domain suffix mapping so DNS operations use the matching provider credentials."],
    filter_empty_title: ["没有匹配的映射", "No matching mappings"],
    filter_empty_desc: ["换一个后缀或服务商关键字，或清除筛选查看全部映射。", "Try another suffix or provider keyword, or clear the filter to view all mappings."],
    clear_filter: ["清除筛选", "Clear Filter"],
    help_summary: ["Token 怎么获取？最长匹配如何生效？", "How to create API tokens & how longest-match works"],
    guide_1_title: ["打开 API Tokens", "Open API Tokens"],
    guide_1_desc: ["Cloudflare 控制台 → 右上角头像 → My Profile → API Tokens → Create Token", "Cloudflare Dashboard → Profile → API Tokens → Create Token"],
    guide_2_title: ["用自定义 Token", "Use a Custom Token"],
    guide_2_desc: [
      "选 Custom token。权限至少 Zone → DNS → Edit；建议再加 Zone → Zone → Read。区域资源选 Include → Specific zone，只包含本映射要用的域名",
      "Choose Custom token. Grant at least Zone → DNS → Edit (and optionally Zone → Zone → Read), scoped to Include → Specific zone for the target domain."
    ],
    guide_3_title: ["创建后立刻复制", "Copy immediately after creation"],
    guide_3_desc: ["Continue to summary → Create Token。密钥只显示一次，粘贴到本页后不会再回显", "Continue to summary → Create Token. The secret is shown only once and will never be echoed after saving here."],
    guide_longest_title: ["最长匹配：", "Longest match: "],
    guide_longest_desc: [
      "同时有 example.com 和 shop.example.com 时，www.shop.example.com 用更长的 shop.example.com。",
      "When both example.com and shop.example.com exist, www.shop.example.com matches the more specific shop.example.com. "
    ],
    guide_link: ["官方步骤与截图", "Official guide & screenshots"],
    guide_footer: [
      "列表、详情和编辑框都不会回显凭证。本页只管理域名后缀到服务商凭证的映射，不管理 DNS 记录。",
      "Credentials are never echoed in lists, details, or edit dialogs. This page manages domain-to-credential mappings only, not individual DNS records."
    ],
    create_desc: [
      "后缀按最长匹配生效；一条后缀只绑定一个服务商。凭证只在提交时发送，保存后不会回显。",
      "Suffixes match by longest match; each suffix binds to one provider. Credentials are sent only on submit and never displayed again."
    ],
    field_suffix: ["域名后缀", "Domain Suffix"],
    field_provider: ["服务商", "Provider"],
    provider_aliyun: ["阿里云解析", "Alibaba Cloud DNS"],
    provider_tencent: ["腾讯云 DNS", "Tencent Cloud DNS"],
    provider_volcengine: ["火山引擎云解析 DNS", "Volcengine DNS"],
    volcengine_help: [
      "填写火山引擎 IAM 用户的访问密钥。域名后缀填公网域名管理中的完整域名，插件自动查找域名 ID，只操作默认线路。",
      "Use a Volcengine IAM access key and the exact public DNS zone name. The plugin looks up the zone ID and manages only the default line."
    ],
    provider_webhook: ["通用 Webhook (HTTPS)", "Generic Webhook (HTTPS)"],
    field_hosted_zone: ["Hosted Zone ID（可选）", "Hosted Zone ID (optional)"],
    field_hosted_zone_ph: ["留空按域名自动查找", "Leave blank to auto-detect by domain"],
    field_webhook_secret: ["Webhook Secret（可选）", "Webhook Secret (optional)"],
    field_webhook_secret_ph: ["用于 Bearer 与 HMAC-SHA256 签名", "Used for Bearer auth & HMAC-SHA256 signature"],
    create_help: ["添加后可在列表里改后缀、轮换凭证或删除；凭证不会写入页面。", "After adding, you can rename the suffix, rotate credentials, or delete; secrets are never written back to the page."],
    cancel: ["取消", "Cancel"],
    submit_create: ["添加映射", "Add Mapping"],
    rename_title: ["修改域名后缀", "Rename Domain Suffix"],
    rename_desc_1: ["当前后缀 ", "Current suffix "],
    rename_desc_2: ["；保存后按新后缀参与最长匹配，原后缀立即失效。", "; after saving, longest-match uses the new suffix and the old suffix stops matching immediately."],
    rename_label: ["新域名后缀", "New Domain Suffix"],
    save_suffix: ["保存后缀", "Save Suffix"],
    rotate_title: ["轮换凭证", "Rotate Credentials"],
    rotate_desc_1: ["为 ", "Enter new credentials for "],
    rotate_desc_2: [" 重新录入凭证；保存后旧凭证立即失效，新凭证不会回显。", "; the old secret is invalidated immediately and the new secret is never echoed."],
    save_cred: ["保存凭证", "Save Credentials"]
  });
}

const providerNamesEn = {
  cloudflare: "Cloudflare",
  aliyun: "Alibaba Cloud DNS",
  "dnspod-cn": "DNSPod .cn",
  "dnspod-com": "DNSPod .com",
  "tencent-dns": "Tencent Cloud DNS",
  volcengine: "Volcengine DNS",
  route53: "AWS Route 53",
  digitalocean: "DigitalOcean DNS",
  hetzner: "Hetzner DNS",
  porkbun: "Porkbun DNS",
  webhook: "Generic Webhook (HTTPS)",
};
const providerLabel = (provider) => (isEn() ? (providerNamesEn[provider] || provider) : (providerNames[provider] || provider));
const credentialLabel = (name) => {
  if (!isEn()) return credentialLabels[name] || "凭证";
  if (name === "hosted_zone_id") return "Hosted Zone ID (optional)";
  if (name === "webhook_secret") return "Webhook Secret (optional)";
  return credentialLabels[name] || "Credential";
};

const providerNames = {
  cloudflare: "Cloudflare",
  aliyun: "阿里云解析",
  "dnspod-cn": "DNSPod .cn",
  "dnspod-com": "DNSPod .com",
  "tencent-dns": "腾讯云 DNS",
  volcengine: "火山引擎云解析 DNS",
  route53: "AWS Route 53",
  digitalocean: "DigitalOcean DNS",
  hetzner: "Hetzner DNS",
  porkbun: "Porkbun DNS",
  webhook: "通用 Webhook (HTTPS)",
};

const credentialFields = {
  cloudflare: ["token"],
  aliyun: ["access_key_id", "access_key_secret"],
  "dnspod-cn": ["token_id", "token"],
  "dnspod-com": ["token_id", "token"],
  "tencent-dns": ["secret_id", "secret_key"],
  volcengine: ["access_key_id", "secret_access_key"],
  route53: ["access_key_id", "secret_access_key", "hosted_zone_id"],
  digitalocean: ["token"],
  hetzner: ["token"],
  porkbun: ["api_key", "secret_api_key"],
  webhook: ["webhook_url", "webhook_secret"],
};

const optionalFields = new Set(["hosted_zone_id", "webhook_secret"]);

const credentialLabels = {
  access_key_id: "AccessKey ID",
  access_key_secret: "AccessKey Secret",
  secret_access_key: "Secret Access Key",
  hosted_zone_id: "Hosted Zone ID（可选）",
  token_id: "Token ID",
  token: "Token",
  secret_id: "SecretId",
  secret_key: "SecretKey",
  api_key: "API Key",
  secret_api_key: "Secret API Key",
  webhook_url: "Webhook HTTPS URL",
  webhook_secret: "Webhook Secret（可选）",
};

const tokenLabels = {
  cloudflare: "Cloudflare DNS Token",
  "dnspod-cn": "Token",
  "dnspod-com": "Token",
  digitalocean: "DigitalOcean API Token",
  hetzner: "Hetzner Cloud API Token",
};

const textFields = new Set([
  "access_key_id",
  "hosted_zone_id",
  "token_id",
  "secret_id",
  "api_key",
  "webhook_url",
]);

const MAX_SECRET_BYTES = 4096;

const nodes = {
  loading: document.getElementById("mapping-loading"),
  error: document.getElementById("mapping-error"),
  errorDesc: document.getElementById("mapping-error-desc"),
  retry: document.getElementById("mapping-retry"),
  unavailable: document.getElementById("mapping-unavailable"),
  denied: document.getElementById("mapping-denied"),
  workspace: document.getElementById("mapping-workspace"),
  addButton: document.getElementById("mapping-add"),
  search: document.getElementById("mapping-search"),
  count: document.getElementById("mapping-count"),
  refresh: document.getElementById("mapping-refresh"),
  status: document.getElementById("mapping-status"),
  list: document.getElementById("mapping-list"),
  empty: document.getElementById("mapping-empty"),
  emptyDesc: document.getElementById("mapping-empty-desc"),
  emptyAdd: document.getElementById("mapping-empty-add"),
  filterEmpty: document.getElementById("mapping-filter-empty"),
  clearFilter: document.getElementById("mapping-clear-filter"),
  createDialog: document.getElementById("mapping-create"),
  createForm: document.getElementById("create-form"),
  createError: document.getElementById("create-error"),
  renameDialog: document.getElementById("mapping-rename"),
  renameForm: document.getElementById("rename-form"),
  renameError: document.getElementById("rename-error"),
  renameCurrent: document.getElementById("rename-current"),
  rotateDialog: document.getElementById("mapping-rotate"),
  rotateForm: document.getElementById("rotate-form"),
  rotateError: document.getElementById("rotate-error"),
  rotateCurrent: document.getElementById("rotate-current"),
  rotateFields: document.getElementById("rotate-fields"),
};

const state = {
  mappings: [],
  access: { can_write: false, can_rotate: false },
  filter: "",
};

const pendingDeletes = new Set();

const providerID = (mapping) => String((mapping && mapping.provider) || "cloudflare");

const fieldsFor = (provider) => credentialFields[provider] || credentialFields.cloudflare;

const openDialog = (dialog) => {
  if (!dialog) return;
  if (window.NREUI && window.NREUI.openDialog) {
    window.NREUI.openDialog(dialog);
  } else if (dialog.showModal) {
    dialog.showModal();
  }
};

const closeDialog = (dialog) => {
  if (!dialog) return;
  if (window.NREUI && window.NREUI.closeDialog) {
    window.NREUI.closeDialog(dialog);
  } else if (dialog.close && dialog.open) {
    dialog.close();
  }
};

const confirmAction = (options) => {
  if (window.NREUI && window.NREUI.confirm) {
    return window.NREUI.confirm(options);
  }
  return Promise.resolve(window.confirm(options.message));
};

const newOperationKey = () => {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return `operation/ui/${Array.from(bytes, (value) => value.toString(16).padStart(2, "0")).join("")}`;
};

const request = async (path, options) => {
  const response = await fetch(path, options || {});
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(payload.error || pick("请求失败，请稍后重试。", "Request failed. Please try again."));
    error.status = response.status;
    throw error;
  }
  return payload;
};

const sendJSON = (path, body) => request(path, {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "X-NRE-Operation-Key": newOperationKey(),
  },
  body: JSON.stringify(body),
});

const showStatus = (message, tone) => {
  if (!nodes.status) return;
  if (!message) {
    nodes.status.hidden = true;
    nodes.status.textContent = "";
    return;
  }
  nodes.status.hidden = false;
  nodes.status.textContent = message;
  nodes.status.dataset.tone = tone || "neutral";
};

const clearFormError = (node) => {
  if (!node) return;
  node.textContent = "";
  node.hidden = true;
};

const showFormError = (node, message) => {
  if (!node) return;
  node.textContent = String(message || pick("保存失败，请稍后重试。", "Save failed. Please try again."));
  node.hidden = false;
};

const formSnapshot = (form) => JSON.stringify(Array.from(new FormData(form).entries()));

const markFormClean = (form) => {
  if (!form) return;
  form.dataset.baseline = formSnapshot(form);
};

const isFormDirty = (form) => {
  if (!form || typeof form.dataset.baseline !== "string") return false;
  return formSnapshot(form) !== form.dataset.baseline;
};

const hasOpenDirtyForm = () => Array.from(document.querySelectorAll("dialog[data-ui-dialog]")).some((dialog) => {
  const form = dialog.querySelector("form");
  return dialog.open === true && isFormDirty(form);
});

const requestDialogClose = async (dialog) => {
  if (!dialog || !dialog.open) return;
  const form = dialog.querySelector("form");
  if (form && form.dataset.busy === "true") {
    closeDialog(dialog);
    return;
  }
  if (isFormDirty(form)) {
    if (dialog.dataset.discardPending === "true") return;
    dialog.dataset.discardPending = "true";
    let discard = false;
    try {
      discard = await confirmAction({
        title: pick("改动尚未保存", "Unsaved changes"),
        message: pick("表单里有未保存的输入。丢弃后这些内容会被清空，凭证需要重新填写。", "This form has unsaved input. Discarding will clear these values and require re-entering credentials."),
        confirmLabel: pick("丢弃修改", "Discard changes"),
        tone: "danger",
      });
    } finally {
      delete dialog.dataset.discardPending;
    }
    if (!discard) return;
  }
  closeDialog(dialog);
};

const clearFieldError = (input) => {
  if (!input) return;
  if (window.NREUI && window.NREUI.clearFieldError) {
    window.NREUI.clearFieldError(input);
    return;
  }
  input.removeAttribute("aria-invalid");
  input.removeAttribute("aria-describedby");
  const field = input.closest(".ui-field");
  const error = field ? field.querySelector(".ui-error-text") : null;
  if (error) error.textContent = "";
};

const clearFieldErrors = (form) => {
  if (!form) return;
  form.querySelectorAll("[aria-invalid='true']").forEach((input) => clearFieldError(input));
};

const showFieldError = (input, message) => {
  if (!input || !message) return false;
  if (window.NREUI && window.NREUI.fieldError) {
    window.NREUI.fieldError(input, message);
  } else {
    input.setAttribute("aria-invalid", "true");
    const field = input.closest(".ui-field") || input.parentElement || input;
    let error = field.querySelector(".ui-error-text");
    if (!error) {
      error = document.createElement("p");
      error.className = "ui-error-text";
      error.setAttribute("role", "alert");
      field.appendChild(error);
    }
    if (!error.id) error.id = `field-error-${Math.random().toString(36).slice(2, 10)}`;
    error.textContent = message;
    input.setAttribute("aria-describedby", error.id);
  }
  if (input.focus) input.focus();
  return true;
};

const credentialBytes = (value) => new TextEncoder().encode(String(value || "")).length;

const suffixLooksInvalid = (value) => {
  let text = String(value || "").trim();
  if (!text || !/^[\x20-\x7e]+$/.test(text)) return true;
  text = text.toLowerCase();
  if (text.endsWith(".")) text = text.slice(0, -1);
  if (!text || text.length > 253 || text.startsWith(".") || text.endsWith(".") || text.includes("..")) return true;
  return text.split(".").some((label) => label.length === 0 || label.length > 63 || label.startsWith("-") || label.endsWith("-") || /[^a-z0-9-]/.test(label));
};

const serverFieldError = (form, error, credentialNames) => {
  if (!form || !error) return null;
  const message = String(error.message || "");
  if (error.status === 409 || /already exists|conflict/i.test(message)) {
    return { name: "suffix", message: pick("该域名后缀已有映射，请改用其他后缀，或先删除原映射。", "This domain suffix already has a mapping. Use another suffix or delete the existing one first.") };
  }
  if (error.status !== 400 && !/invalid|confirmation required/i.test(message)) return null;
  const suffix = form.elements.namedItem("suffix");
  if (suffix && suffix.value !== undefined && suffixLooksInvalid(suffix.value)) {
    return { name: "suffix", message: pick("请输入合法的域名后缀，例如 example.com；只允许字母、数字、连字符和点。", "Enter a valid domain suffix such as example.com (letters, digits, hyphens, and dots only).") };
  }
  for (const name of credentialNames || []) {
    const input = form.elements.namedItem(name);
    if (!input) continue;
    if (!optionalFields.has(name) && !String(input.value || "")) return { name, message: pick(`请填写${credentialLabels[name] || "凭证"}。`, `Please enter ${credentialLabel(name)}.`) };
    if (credentialBytes(input.value) > MAX_SECRET_BYTES) return { name, message: pick(`${credentialLabels[name] || "凭证"}过长，请确认后重试。`, `${credentialLabel(name)} is too long. Check the value and try again.`) };
  }
  return null;
};

const showSubmitError = (form, alert, error, credentialNames) => {
  clearFieldErrors(form);
  const field = serverFieldError(form, error, credentialNames);
  if (field && showFieldError(form.elements.namedItem(field.name), field.message)) {
    clearFormError(alert);
    return;
  }
  showFormError(alert, error.message);
};

const bindFieldErrorClearing = (form) => {
  const clear = (event) => {
    const input = event.target;
    if (input && input.getAttribute && input.getAttribute("aria-invalid") === "true") clearFieldError(input);
  };
  form.addEventListener("input", clear);
  form.addEventListener("change", clear);
};

[nodes.createForm, nodes.renameForm, nodes.rotateForm].forEach(bindFieldErrorClearing);

const isBusy = (form) => form.dataset.busy === "true";

const setFormBusy = (form, busy) => {
  form.dataset.busy = busy ? "true" : "false";
  const submit = form.querySelector("button[type='submit']");
  if (window.NREUI && window.NREUI.setBusy) {
    window.NREUI.setBusy(submit, busy);
  } else if (submit) {
    submit.disabled = busy;
  }
};

const syncCredentialFields = (form) => {
  const provider = String(new FormData(form).get("provider") || form.dataset.provider || "cloudflare");
  const active = new Set(fieldsFor(provider));
  form.querySelector("#volcengine-help").hidden = provider !== "volcengine";
  form.querySelectorAll("[data-credential]").forEach((field) => {
    const name = field.getAttribute("data-credential");
    const enabled = active.has(name);
    const optional = optionalFields.has(name) || field.getAttribute("data-optional") === "true";
    field.hidden = !enabled;
    field.querySelectorAll("input").forEach((input) => {
      input.disabled = !enabled;
      input.required = enabled && !optional;
    });
    if (name === "token") {
      const label = field.querySelector(".ui-label");
      if (label) label.textContent = tokenLabels[provider] || "Token";
    }
  });
};

const credentialField = (name, provider) => {
  const field = document.createElement("label");
  field.className = "ui-field ui-field--full";
  const label = document.createElement("span");
  label.className = "ui-label";
  label.textContent = name === "token" ? (tokenLabels[provider] || "Token") : credentialLabel(name);
  const input = document.createElement("input");
  input.className = "ui-input";
  input.name = name;
  input.type = name === "webhook_url" ? "url" : textFields.has(name) ? "text" : "password";
  input.autocomplete = textFields.has(name) ? "off" : "new-password";
  input.spellcheck = false;
  input.required = !optionalFields.has(name);
  field.append(label, input);
  return field;
};

const matches = (mapping, needle) => {
  if (!needle) return true;
  const provider = providerID(mapping);
  return `${mapping.suffix || ""} ${providerNames[provider] || ""} ${providerNamesEn[provider] || ""} ${provider}`.toLowerCase().includes(needle);
};

const rowAction = (action, label, mapping, extraClass) => {
  const button = document.createElement("button");
  button.type = "button";
  button.className = `ui-btn ui-btn--sm ${extraClass}`;
  button.setAttribute("data-row-action", action);
  button.setAttribute("data-suffix", mapping.suffix || "");
  button.setAttribute("data-provider", providerID(mapping));
  button.setAttribute("aria-label", `${label} ${mapping.suffix || ""}`.trim());
  button.textContent = label;
  return button;
};

const cell = (className, text) => {
  const node = document.createElement("td");
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
};

const buildRow = (mapping, canWrite, canRotate) => {
  const provider = providerID(mapping);
  const row = document.createElement("tr");
  row.className = "mapping";
  row.dataset.suffix = mapping.suffix || "";

  const suffix = cell("mapping-suffix", mapping.suffix || "");
  const providerCell = cell("mapping-provider", providerLabel(provider));

  const statusCell = cell("mapping-status");
  const badge = document.createElement("span");
  badge.className = `ui-badge ${mapping.configured ? "ui-badge--success" : "ui-badge--warning"}`;
  badge.textContent = mapping.configured ? pick("已配置", "Configured") : pick("未配置", "Not Configured");
  statusCell.append(badge);

  const revision = cell("mapping-revision", mapping.updated_at ? pick(`修订 #${mapping.updated_at}`, `Rev #${mapping.updated_at}`) : "—");

  const actions = cell("ui-table__actions mapping-actions");
  if (canWrite) actions.append(rowAction("rename", pick("改后缀", "Rename"), mapping, "ui-btn--ghost"));
  if (canRotate) actions.append(rowAction("rotate", pick("轮换凭证", "Rotate"), mapping, "ui-btn--ghost"));
  if (canWrite) actions.append(rowAction("delete", pick("删除", "Delete"), mapping, "ui-btn--danger-soft"));
  if (!canWrite && !canRotate) {
    const readOnly = document.createElement("span");
    readOnly.className = "ui-tertiary";
    readOnly.textContent = pick("只读", "Read-only");
    actions.append(readOnly);
  }

  row.append(suffix, providerCell, statusCell, revision, actions);
  return row;
};

const buildTable = (mappings, canWrite, canRotate) => {
  const wrap = document.createElement("div");
  wrap.className = "ui-table-wrap";
  const table = document.createElement("table");
  table.className = "ui-table";
  table.setAttribute("aria-label", pick("已保存的域名后缀映射", "Saved domain suffix mappings"));

  const thead = document.createElement("thead");
  const headRow = document.createElement("tr");
  const headers = [
    [pick("域名后缀", "Domain Suffix"), ""],
    [pick("服务商", "Provider"), ""],
    [pick("状态", "Status"), ""],
    [pick("修订", "Revision"), "ui-table__num"],
    [pick("操作", "Actions"), "ui-table__actions"],
  ];
  for (const [label, className] of headers) {
    const th = document.createElement("th");
    th.scope = "col";
    if (className) th.className = className;
    th.textContent = label;
    headRow.append(th);
  }
  thead.append(headRow);

  const body = document.createElement("tbody");
  for (const mapping of mappings) {
    body.append(buildRow(mapping, canWrite, canRotate));
  }
  table.append(thead, body);
  wrap.append(table);
  return wrap;
};

const render = () => {
  const canWrite = state.access.can_write === true;
  const canRotate = state.access.can_rotate === true;
  nodes.addButton.hidden = !canWrite;
  nodes.emptyAdd.hidden = !canWrite;
  nodes.emptyDesc.textContent = canWrite
    ? pick("添加第一条域名后缀映射后，DNS 查询会使用对应服务商的凭证。", "Add your first domain suffix mapping so DNS operations use the matching provider credentials.")
    : pick("还没有映射。当前账号只有查看权限，请联系管理员添加。", "No mappings yet. Your account has read-only access; contact an administrator to add one.");

  const needle = state.filter.trim().toLowerCase();
  const total = state.mappings.length;
  const visible = state.mappings.filter((mapping) => matches(mapping, needle));
  nodes.count.textContent = needle && visible.length !== total
    ? pick(`筛选 ${visible.length} / ${total} 条`, `Filtered ${visible.length} / ${total}`)
    : pick(`${total} 条映射`, `${total} mapping${total === 1 ? "" : "s"}`);

  nodes.list.replaceChildren();
  nodes.list.hidden = false;
  nodes.empty.hidden = total !== 0;
  nodes.filterEmpty.hidden = true;

  if (total === 0) {
    nodes.list.hidden = true;
    return;
  }
  if (visible.length === 0) {
    nodes.list.hidden = true;
    nodes.filterEmpty.hidden = false;
    return;
  }
  nodes.list.append(buildTable(visible, canWrite, canRotate));
};

const refreshMappings = async () => {
  const payload = await request("api/mappings", { headers: { Accept: "application/json" } });
  state.mappings = Array.isArray(payload.mappings) ? payload.mappings : [];
  const access = payload.access || {};
  state.access = { can_write: access.can_write === true, can_rotate: access.can_rotate === true };
  render();
};

const setState = (name) => {
  nodes.loading.hidden = name !== "loading";
  nodes.error.hidden = name !== "error";
  nodes.unavailable.hidden = name !== "unavailable";
  nodes.denied.hidden = name !== "denied";
  nodes.workspace.hidden = name !== "ready";
};

const load = async () => {
  setState("loading");
  try {
    await refreshMappings();
    setState("ready");
  } catch (error) {
    if (error.status === 403) {
      setState("denied");
      return;
    }
    if (error.status === 503) {
      setState("unavailable");
      return;
    }
    nodes.errorDesc.textContent = error.message || pick("请重试；如果持续失败，请检查宿主连接后刷新页面。", "Please retry. If the issue persists, check host connectivity and refresh.");
    setState("error");
  }
};

const refreshAfterWrite = async (message) => {
  try {
    await refreshMappings();
    showStatus(message, "success");
  } catch (error) {
    showStatus(pick(`${message}但列表刷新失败：${error.message}`, `${message} However, refreshing the list failed: ${error.message}`), "danger");
  }
};

const openCreate = () => {
  nodes.createForm.reset();
  syncCredentialFields(nodes.createForm);
  clearFormError(nodes.createError);
  clearFieldErrors(nodes.createForm);
  markFormClean(nodes.createForm);
  showStatus("");
  openDialog(nodes.createDialog);
};

const openRename = (mapping) => {
  nodes.renameForm.reset();
  nodes.renameForm.dataset.suffix = mapping.suffix || "";
  nodes.renameCurrent.textContent = mapping.suffix || "";
  clearFormError(nodes.renameError);
  clearFieldErrors(nodes.renameForm);
  markFormClean(nodes.renameForm);
  showStatus("");
  openDialog(nodes.renameDialog);
};

const openRotate = (mapping) => {
  const provider = providerID(mapping);
  nodes.rotateForm.reset();
  nodes.rotateForm.dataset.suffix = mapping.suffix || "";
  nodes.rotateForm.dataset.provider = provider;
  nodes.rotateCurrent.textContent = mapping.suffix || "";
  nodes.rotateFields.replaceChildren(...fieldsFor(provider).map((name) => credentialField(name, provider)));
  clearFormError(nodes.rotateError);
  clearFieldErrors(nodes.rotateForm);
  markFormClean(nodes.rotateForm);
  showStatus("");
  openDialog(nodes.rotateDialog);
};

const removeMapping = async (mapping, trigger) => {
  const current = mapping.suffix || "";
  if (pendingDeletes.has(current)) return;
  pendingDeletes.add(current);
  const row = trigger && trigger.closest ? trigger.closest("tr") : null;
  const rowButtons = row ? Array.from(row.querySelectorAll("[data-row-action]")) : [];
  try {
    const confirmed = await confirmAction({
      title: pick("删除映射", "Delete Mapping"),
      message: pick(
        `确认对 ${current} 执行删除？删除后该后缀及其子域名的查询会失去映射，映射和凭证会一并删除，删除后不可恢复。取消不会更改映射。`,
        `Delete mapping for ${current}? Queries for this suffix and its subdomains will lose their mapping, and both mapping and credentials will be deleted permanently. Cancelling makes no changes.`
      ),
      confirmLabel: pick("删除映射", "Delete Mapping"),
      tone: "danger",
    });
    if (!confirmed) {
      showStatus(pick("已取消，映射未更改。", "Cancelled. Mapping unchanged."), "neutral");
      return;
    }
    for (const button of rowButtons) button.disabled = true;
    if (trigger) {
      trigger.textContent = pick("正在删除…", "Deleting...");
      trigger.setAttribute("aria-busy", "true");
    }
    if (row) row.dataset.busy = "true";
    showStatus(pick(`正在删除 ${current}…`, `Deleting ${current}...`), "neutral");
    try {
      await sendJSON(`api/mappings/${encodeURIComponent(current)}/delete`, { confirm: current });
      await refreshAfterWrite(pick("已删除映射。", "Mapping deleted."));
    } catch (error) {
      showStatus(error.message, "danger");
    }
  } finally {
    pendingDeletes.delete(current);
    for (const button of rowButtons) button.disabled = false;
    if (trigger) {
      trigger.textContent = pick("删除", "Delete");
      trigger.removeAttribute("aria-busy");
    }
    if (row) delete row.dataset.busy;
  }
};

nodes.list.addEventListener("click", (event) => {
  const trigger = event.target.closest ? event.target.closest("[data-row-action]") : null;
  if (!trigger || !nodes.list.contains(trigger)) return;
  const suffix = trigger.getAttribute("data-suffix") || "";
  const mapping = state.mappings.find((item) => item.suffix === suffix);
  if (!mapping) return;
  const action = trigger.getAttribute("data-row-action");
  if (action === "rename") {
    openRename(mapping);
  } else if (action === "rotate") {
    openRotate(mapping);
  } else if (action === "delete") {
    void removeMapping(mapping, trigger);
  }
});

document.addEventListener("click", (event) => {
  const trigger = event.target.closest ? event.target.closest("[data-open-create]") : null;
  if (!trigger) return;
  openCreate();
});

document.querySelectorAll("[data-ui-close]").forEach((button) => {
  button.addEventListener("click", () => {
    void requestDialogClose(button.closest("dialog"));
  });
});

nodes.search.addEventListener("input", () => {
  state.filter = nodes.search.value;
  render();
});

nodes.clearFilter.addEventListener("click", () => {
  nodes.search.value = "";
  state.filter = "";
  render();
  nodes.search.focus();
});

nodes.refresh.addEventListener("click", async () => {
  nodes.refresh.disabled = true;
  try {
    await refreshMappings();
    showStatus(pick("已刷新映射列表。", "Mapping list refreshed."), "neutral");
  } catch (error) {
    showStatus(error.message, "danger");
  } finally {
    nodes.refresh.disabled = false;
  }
});

nodes.retry.addEventListener("click", () => {
  if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    render();
    syncCredentialFields(nodes.createForm);
  });
}

void load();
});

nodes.createForm.querySelector("select[name='provider']").addEventListener("change", () => {
  syncCredentialFields(nodes.createForm);
});

nodes.createForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (isBusy(nodes.createForm) || !nodes.createForm.reportValidity()) return;
  const data = new FormData(nodes.createForm);
  const provider = String(data.get("provider") || "cloudflare");
  const body = {
    suffix: String(data.get("suffix") || "").trim(),
    provider,
  };
  for (const name of fieldsFor(provider)) {
    body[name] = String(data.get(name) || "");
  }
  clearFormError(nodes.createError);
  clearFieldErrors(nodes.createForm);
  setFormBusy(nodes.createForm, true);
  try {
    await sendJSON("api/mappings", body);
    closeDialog(nodes.createDialog);
    await refreshAfterWrite(pick("已添加映射。", "Mapping added."));
  } catch (error) {
    showSubmitError(nodes.createForm, nodes.createError, error, fieldsFor(provider));
  } finally {
    setFormBusy(nodes.createForm, false);
  }
});

nodes.renameForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (isBusy(nodes.renameForm) || !nodes.renameForm.reportValidity()) return;
  const current = nodes.renameForm.dataset.suffix || "";
  const next = String(new FormData(nodes.renameForm).get("suffix") || "").trim();
  if (!current || !next) return;
  clearFormError(nodes.renameError);
  clearFieldErrors(nodes.renameForm);
  setFormBusy(nodes.renameForm, true);
  try {
    await sendJSON(`api/mappings/${encodeURIComponent(current)}/rename`, { suffix: next, confirm: current });
    closeDialog(nodes.renameDialog);
    await refreshAfterWrite(pick("已修改域名后缀。", "Domain suffix updated."));
  } catch (error) {
    showSubmitError(nodes.renameForm, nodes.renameError, error, []);
  } finally {
    setFormBusy(nodes.renameForm, false);
  }
});

nodes.rotateForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (isBusy(nodes.rotateForm) || !nodes.rotateForm.reportValidity()) return;
  const current = nodes.rotateForm.dataset.suffix || "";
  const provider = nodes.rotateForm.dataset.provider || "cloudflare";
  if (!current) return;
  const data = new FormData(nodes.rotateForm);
  const body = { confirm: current, provider };
  for (const name of fieldsFor(provider)) {
    body[name] = String(data.get(name) || "");
  }
  clearFormError(nodes.rotateError);
  clearFieldErrors(nodes.rotateForm);
  setFormBusy(nodes.rotateForm, true);
  try {
    await sendJSON(`api/mappings/${encodeURIComponent(current)}/rotate`, body);
    closeDialog(nodes.rotateDialog);
    await refreshAfterWrite(pick("凭证已轮换，页面不会回显。", "Credentials rotated and will not be echoed."));
  } catch (error) {
    showSubmitError(nodes.rotateForm, nodes.rotateError, error, fieldsFor(provider));
  } finally {
    setFormBusy(nodes.rotateForm, false);
  }
});

nodes.createDialog.addEventListener("close", () => {
  nodes.createForm.reset();
  syncCredentialFields(nodes.createForm);
  clearFormError(nodes.createError);
  nodes.createForm.dataset.busy = "false";
});

nodes.renameDialog.addEventListener("close", () => {
  nodes.renameForm.reset();
  clearFormError(nodes.renameError);
  nodes.renameForm.dataset.busy = "false";
  delete nodes.renameForm.dataset.suffix;
});

nodes.rotateDialog.addEventListener("close", () => {
  nodes.rotateForm.reset();
  nodes.rotateFields.replaceChildren();
  clearFormError(nodes.rotateError);
  nodes.rotateForm.dataset.busy = "false";
  delete nodes.rotateForm.dataset.suffix;
  delete nodes.rotateForm.dataset.provider;
});

const mappingDialogs = [nodes.createDialog, nodes.renameDialog, nodes.rotateDialog];

for (const dialog of mappingDialogs) {
  // <dialog> cancel events are not cancelable; intercept the Escape keydown so
  // the discard confirmation can keep the dialog open until the choice is made.
  dialog.addEventListener("keydown", (event) => {
    if (event.key !== "Escape" || event.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    void requestDialogClose(dialog);
  });
  dialog.addEventListener("click", (event) => {
    if (event.target !== dialog) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    void requestDialogClose(dialog);
  }, true);
}

// While the kit confirmation is on top, Chrome sends one Escape close request to
// every open modal dialog. Cancel the confirmation instead of losing the form.
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.isComposing) return;
  const open = Array.from(document.querySelectorAll("dialog[open]"));
  const top = open[open.length - 1];
  if (!top || mappingDialogs.includes(top)) return;
  if (!open.some((dialog) => mappingDialogs.includes(dialog))) return;
  const cancel = top.querySelector("[data-ui-cancel]");
  if (!cancel) return;
  event.preventDefault();
  event.stopImmediatePropagation();
  cancel.click();
}, true);

window.addEventListener("beforeunload", (event) => {
  if (!hasOpenDirtyForm()) return;
  event.preventDefault();
  event.returnValue = "";
});

if (i18n && typeof i18n.onChange === "function") {
  i18n.onChange(() => {
    render();
    syncCredentialFields(nodes.createForm);
  });
}

void load();
