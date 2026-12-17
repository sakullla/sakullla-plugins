(() => {
  "use strict";

  const root = document.getElementById("rl-app");
  const statusText = document.getElementById("rl-status-text");
  const refreshBtn = document.getElementById("rl-refresh");
  const resetBtn = document.getElementById("rl-reset");

  async function loadState() {
    try {
      const response = await fetch("api/state", { credentials: "same-origin" });
      const data = await response.json();
      if (!response.ok || !data.ready) {
        statusText.textContent = data.error || "暂时无法加载速率限制状态。";
        return;
      }
      const enabled = data.config && data.config.enabled ? "已启用" : "已停用";
      const maxKeys = data.config ? data.config.max_keys : 0;
      statusText.textContent = `状态：${enabled} · 最大键数：${maxKeys}`;
      if (root) {
        root.dataset.ready = "true";
      }
    } catch (_err) {
      statusText.textContent = "暂时无法连接速率限制管理接口。";
    }
  }

  async function resetConfig() {
    try {
      const response = await fetch("api/reset", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json" },
        body: "{}"
      });
      if (response.ok) {
        await loadState();
      }
    } catch (_err) {
      statusText.textContent = "重置速率限制配置失败。";
    }
  }

  if (refreshBtn) {
    refreshBtn.addEventListener("click", loadState);
  }
  if (resetBtn) {
    resetBtn.addEventListener("click", resetConfig);
  }
  loadState();
})();
