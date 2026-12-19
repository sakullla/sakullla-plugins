// Visual Form Wizard <-> Compose YAML & Custom Template Library for docker-app v0.5.0.
(() => {
  const BASIC_SERVICE_KEYS = new Set(["image", "restart", "ports", "volumes", "container_name"]);
  const BASIC_TOP_KEYS = new Set(["services"]);

  const quoteYaml = (val) => {
    const s = String(val || "").trim();
    if (!s) return '""';
    if (/^[A-Za-z0-9._/@:+-]+$/.test(s) && !/^(true|false|yes|no|on|off|null|~)$/i.test(s)) {
      return s;
    }
    return JSON.stringify(s);
  };

  const unquoteScalar = (raw) => {
    const s = String(raw || "").trim();
    if ((s.startsWith('"') && s.endsWith('"')) || (s.startsWith("'") && s.endsWith("'"))) {
      return s.slice(1, -1);
    }
    return s;
  };

  const formToYaml = (state) => {
    const service = String(state.service || "web").trim().toLowerCase().replace(/[^a-z0-9_-]/g, "-") || "web";
    const image = String(state.image || "").trim();
    const restart = String(state.restart || "unless-stopped").trim();
    const ports = (Array.isArray(state.ports) ? state.ports : [])
      .map((p) => {
        const host = String(p.host || "").trim();
        const container = String(p.container || "").trim();
        if (!host || !container) return "";
        return `${host}:${container}`;
      })
      .filter(Boolean);
    const volumes = (Array.isArray(state.volumes) ? state.volumes : [])
      .map((v) => {
        const host = String(v.host || "").trim();
        const container = String(v.container || "").trim();
        if (!host || !container) return "";
        return `${host}:${container}`;
      })
      .filter(Boolean);

    const lines = ["services:", `  ${service}:`];
    if (image) lines.push(`    image: ${quoteYaml(image)}`);
    if (restart && restart !== "none") lines.push(`    restart: ${restart}`);
    if (ports.length) {
      lines.push("    ports:");
      ports.forEach((p) => lines.push(`      - ${JSON.stringify(p)}`));
    }
    if (volumes.length) {
      lines.push("    volumes:");
      volumes.forEach((v) => lines.push(`      - ${JSON.stringify(v)}`));
    }
    return `${lines.join("\n")}\n`;
  };

  // Parse basic single-service YAML; detect advanced fields or multi-service configs
  // so switching to form mode never silently drops user hand-written YAML.
  const yamlToForm = (rawText) => {
    const text = String(rawText || "").trim();
    if (!text) {
      return {
        supported: true,
        state: {
          service: "web",
          image: "",
          restart: "unless-stopped",
          ports: [{ host: "8080", container: "80" }],
          volumes: [],
        },
      };
    }

    const lines = text.split("\n");
    const unsupported = [];
    let inServices = false;
    let serviceCount = 0;
    let currentService = "";
    let currentListKey = "";
    const state = {
      service: "web",
      image: "",
      restart: "unless-stopped",
      ports: [],
      volumes: [],
    };

    for (const rawLine of lines) {
      const stripped = rawLine.replace(/\s+#.*$/, "");
      if (!stripped.trim() || /^\s*#/.test(rawLine)) continue;
      const indent = stripped.match(/^(\s*)/)[1].length;
      const trimmed = stripped.trim();

      if (indent === 0) {
        const m = trimmed.match(/^([A-Za-z0-9_-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        const key = m[1];
        if (!BASIC_TOP_KEYS.has(key)) {
          unsupported.push(key);
          inServices = false;
          continue;
        }
        inServices = true;
        currentListKey = "";
        continue;
      }

      if (!inServices) continue;

      if (indent === 2) {
        const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        serviceCount += 1;
        if (serviceCount > 1) {
          unsupported.push(`multi-service:${m[1]}`);
          continue;
        }
        currentService = m[1];
        state.service = currentService;
        currentListKey = "";
        continue;
      }

      if (indent === 4 && currentService && serviceCount === 1) {
        const m = trimmed.match(/^([A-Za-z0-9_.-]+):\s*(.*)$/);
        if (!m) {
          unsupported.push(trimmed.slice(0, 32));
          continue;
        }
        const key = m[1];
        const val = unquoteScalar(m[2]);
        if (!BASIC_SERVICE_KEYS.has(key)) {
          unsupported.push(key);
          currentListKey = "";
          continue;
        }
        if (key === "image") {
          state.image = val;
          currentListKey = "";
        } else if (key === "restart") {
          state.restart = val || "unless-stopped";
          currentListKey = "";
        } else if (key === "ports" || key === "volumes") {
          currentListKey = key;
          if (val && val.startsWith("[")) unsupported.push(key);
        } else {
          currentListKey = "";
        }
        continue;
      }

      if (indent >= 6 && currentListKey && serviceCount === 1) {
        const m = trimmed.match(/^-\s+(.+)$/);
        if (!m) {
          unsupported.push(currentListKey);
          continue;
        }
        const entry = unquoteScalar(m[1]);
        if (currentListKey === "ports") {
          const parts = entry.split(":");
          if (parts.length === 2) {
            state.ports.push({ host: parts[0].trim(), container: parts[1].trim() });
          } else if (parts.length === 3) {
            state.ports.push({ host: `${parts[0].trim()}:${parts[1].trim()}`, container: parts[2].trim() });
          } else {
            unsupported.push("ports");
          }
        } else if (currentListKey === "volumes") {
          const idx = entry.indexOf(":");
          if (idx > 0) {
            const rest = entry.slice(idx + 1);
            if (rest.includes(":")) unsupported.push("volumes-mode");
            else state.volumes.push({ host: entry.slice(0, idx).trim(), container: rest.trim() });
          } else {
            unsupported.push("volumes");
          }
        }
        continue;
      }

      unsupported.push(trimmed.slice(0, 32));
    }

    if (unsupported.length > 0 || serviceCount === 0) {
      return {
        supported: false,
        unsupportedKeys: [...new Set(unsupported)],
        state,
      };
    }
    return { supported: true, state };
  };

  const stripEnvValuesToKeys = (rawEnv) => {
    const keys = [];
    const seen = new Set();
    String(rawEnv || "").split(/\r?\n/).forEach((line) => {
      const trimmed = line.trim();
      if (!trimmed || trimmed.startsWith("#")) return;
      const m = trimmed.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=/);
      if (m && !seen.has(m[1])) {
        seen.add(m[1]);
        keys.push(m[1]);
      }
    });
    return keys.sort();
  };

  const formatEnvPlaceholders = (keys) => (Array.isArray(keys) ? keys : [])
    .filter((k) => /^[A-Za-z_][A-Za-z0-9_]*$/.test(String(k || "").trim()))
    .map((k) => `${k.trim()}=`)
    .join("\n");

  const parseEnvForWizard = (rawEnv) => {
    const rows = [];
    const comments = [];
    String(rawEnv || "").split(/\r?\n/).forEach((line) => {
      const trimmed = line.trim();
      if (!trimmed) return;
      if (trimmed.startsWith("#")) {
        comments.push(line);
        return;
      }
      const m = line.match(/^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$/);
      if (m) {
        let val = m[2];
        if ((val.startsWith('"') && val.endsWith('"') && val.length >= 2)
          || (val.startsWith("'") && val.endsWith("'") && val.length >= 2)) {
          val = val.slice(1, -1);
        }
        rows.push({ key: m[1], value: val });
      } else {
        comments.push(line);
      }
    });
    return { rows, comments };
  };

  const serializeEnvFromWizard = (rows, comments = []) => {
    const lines = [...comments];
    (Array.isArray(rows) ? rows : []).forEach(({ key, value }) => {
      const k = String(key || "").trim();
      if (!k) return;
      const v = String(value ?? "");
      const needsQuote = /[\s#"']/.test(v);
      const formatted = needsQuote ? `"${v.replace(/\\/g, "\\\\").replace(/"/g, '\\"')}"` : v;
      lines.push(`${k}=${formatted}`);
    });
    return lines.length ? `${lines.join("\n")}\n` : "";
  };

  const formatUnsupportedFieldLabel = (key) => {
    const s = String(key || "").trim();
    if (!s) return "";
    if (s.startsWith("multi-service:")) {
      return `多服务（${s.slice("multi-service:".length)}）`;
    }
    if (s === "volumes-mode") return "带权限后缀的 volumes";
    return s;
  };

  const PAIR_SPECS = {
    port: {
      leftHeader: "宿主机端口",
      rightHeader: "容器端口",
      sep: ":",
      leftPlaceholder: "8080",
      rightPlaceholder: "80",
      leftAria: "宿主机端口",
      rightAria: "容器端口",
    },
    volume: {
      leftHeader: "宿主机相对路径",
      rightHeader: "容器内路径",
      sep: ":",
      leftPlaceholder: "./data",
      rightPlaceholder: "/app/data",
      leftAria: "宿主机相对路径",
      rightAria: "容器内路径",
    },
    env: {
      leftHeader: "变量名",
      rightHeader: "变量值",
      sep: "=",
      leftPlaceholder: "APP_ENV",
      rightPlaceholder: "production",
      leftAria: "环境变量名",
      rightAria: "环境变量值",
    },
  };

  const mountCreateFormWizard = (deps) => {
    const {
      modeSwitch,
      yamlPane,
      formPane,
      warningBox,
      warningResetBtn,
      warningBackBtn,
      serviceInput,
      imageInput,
      restartSelect,
      portsList,
      addPortBtn,
      volumesList,
      addVolumeBtn,
      envList,
      addEnvBtn,
      composeInput,
      envInput,
      onSyncYaml,
      onSyncEnv,
    } = deps;

    if (!modeSwitch || !formPane || !composeInput) {
      return {
        setMode() {},
        getMode: () => "yaml",
        reset() {},
        syncFromYaml() {},
      };
    }

    let mode = "yaml";
    let preservedEnvComments = [];
    let syncingEnv = false;

    const syncPairHeader = (container, kind) => {
      if (!container) return;
      const hasRows = container.querySelectorAll(".wizard-pair-row").length > 0;
      let header = container.querySelector(":scope > .wizard-pair-header");
      if (!hasRows) {
        if (header) header.remove();
        return;
      }
      if (!header) {
        const spec = PAIR_SPECS[kind] || PAIR_SPECS.port;
        header = document.createElement("div");
        header.className = "wizard-pair-header";
        header.setAttribute("aria-hidden", "true");
        const left = document.createElement("span");
        left.textContent = spec.leftHeader;
        const sep = document.createElement("span");
        sep.className = "wizard-pair-sep";
        sep.textContent = spec.sep;
        const right = document.createElement("span");
        right.textContent = spec.rightHeader;
        const act = document.createElement("span");
        header.append(left, sep, right, act);
        container.prepend(header);
      }
    };

    const addPairRow = (container, kind, initial = { host: "", container: "" }) => {
      if (!container) return;
      const spec = PAIR_SPECS[kind] || PAIR_SPECS.port;
      const row = document.createElement("div");
      row.className = "wizard-pair-row";
      row.dataset.wizardPair = kind;

      const leftInput = document.createElement("input");
      leftInput.type = "text";
      leftInput.className = "ui-input";
      leftInput.dataset.wizardField = kind === "env" ? "env_key" : `${kind}_host`;
      leftInput.autocomplete = "off";
      leftInput.spellcheck = false;
      leftInput.value = kind === "env" ? (initial.key || "") : (initial.host || "");
      leftInput.placeholder = spec.leftPlaceholder;
      leftInput.setAttribute("aria-label", spec.leftAria);

      const sep = document.createElement("span");
      sep.className = "wizard-pair-sep";
      sep.textContent = spec.sep;
      sep.setAttribute("aria-hidden", "true");

      const rightInput = document.createElement("input");
      rightInput.type = "text";
      rightInput.className = "ui-input";
      rightInput.dataset.wizardField = kind === "env" ? "env_value" : `${kind}_target`;
      rightInput.autocomplete = "off";
      rightInput.spellcheck = false;
      rightInput.value = kind === "env" ? (initial.value ?? "") : (initial.container || "");
      rightInput.placeholder = spec.rightPlaceholder;
      rightInput.setAttribute("aria-label", spec.rightAria);

      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      removeBtn.textContent = "删除";
      removeBtn.addEventListener("click", () => {
        row.remove();
        syncPairHeader(container, kind);
        if (kind === "env") syncWizardEnvToTextarea();
        else syncFormToYaml();
      });

      const onChange = kind === "env" ? syncWizardEnvToTextarea : syncFormToYaml;
      leftInput.addEventListener("input", onChange);
      rightInput.addEventListener("input", onChange);
      row.append(leftInput, sep, rightInput, removeBtn);
      container.append(row);
      syncPairHeader(container, kind);
    };

    const readFormState = () => {
      const readPairs = (container) => Array.from(container ? container.querySelectorAll(".wizard-pair-row") : []).map((row) => {
        const inputs = row.querySelectorAll("input");
        return {
          host: inputs[0] ? inputs[0].value.trim() : "",
          container: inputs[1] ? inputs[1].value.trim() : "",
        };
      });
      return {
        service: serviceInput ? serviceInput.value.trim() : "web",
        image: imageInput ? imageInput.value.trim() : "",
        restart: restartSelect ? restartSelect.value : "unless-stopped",
        ports: readPairs(portsList),
        volumes: readPairs(volumesList),
      };
    };

    const readEnvRows = () => Array.from(envList ? envList.querySelectorAll(".wizard-pair-row") : []).map((row) => {
      const inputs = row.querySelectorAll("input");
      return {
        key: inputs[0] ? inputs[0].value.trim() : "",
        value: inputs[1] ? inputs[1].value : "",
      };
    });

    const fillEnvFromTextarea = () => {
      if (!envList || !envInput) return;
      const parsed = parseEnvForWizard(envInput.value);
      preservedEnvComments = parsed.comments;
      envList.replaceChildren();
      parsed.rows.forEach((row) => addPairRow(envList, "env", row));
      syncPairHeader(envList, "env");
    };

    const syncWizardEnvToTextarea = () => {
      if ((mode !== "form" && mode !== "split") || !envInput) return;
      syncingEnv = true;
      try {
        const serialized = serializeEnvFromWizard(readEnvRows(), preservedEnvComments);
        envInput.value = serialized;
        if (typeof onSyncEnv === "function") onSyncEnv(serialized);
      } finally {
        syncingEnv = false;
      }
    };

    const fillFormState = (state) => {
      if (serviceInput) serviceInput.value = state.service || "web";
      if (imageInput) imageInput.value = state.image || "";
      if (restartSelect) restartSelect.value = state.restart || "unless-stopped";
      if (portsList) {
        portsList.replaceChildren();
        (state.ports || []).forEach((p) => addPairRow(portsList, "port", p));
        syncPairHeader(portsList, "port");
      }
      if (volumesList) {
        volumesList.replaceChildren();
        (state.volumes || []).forEach((v) => addPairRow(volumesList, "volume", v));
        syncPairHeader(volumesList, "volume");
      }
      fillEnvFromTextarea();
    };

    const syncFormToYaml = () => {
      if (mode !== "form" && mode !== "split") return;
      const yaml = formToYaml(readFormState());
      syncingYamlFromForm = true;
      composeInput.value = yaml;
      if (typeof onSyncYaml === "function") onSyncYaml(yaml);
      syncingYamlFromForm = false;
    };

    const syncGridLayout = () => {
      const grid = document.querySelector("#create-composer-grid");
      if (grid) grid.dataset.layout = mode;
    };

    const updateModeButtons = () => {
      modeSwitch.querySelectorAll("[data-create-mode]").forEach((btn) => {
        btn.setAttribute("aria-pressed", String(btn.dataset.createMode === mode));
      });
      syncGridLayout();
    };

    const updateWarningCopy = (unsupportedKeys) => {
      if (!warningBox) return;
      const p = warningBox.querySelector("p");
      if (!p) return;
      const labels = (Array.isArray(unsupportedKeys) ? unsupportedKeys : [])
        .map(formatUnsupportedFieldLabel)
        .filter(Boolean);
      if (labels.length) {
        p.textContent = `当前 YAML 包含可视化表单暂不支持的字段（${labels.join("、")}）。为避免丢失配置，请留在 YAML 模式编辑，或主动重置为表单。`;
      } else {
        p.textContent = "当前 YAML 缺少有效的单服务 services 定义，表单向导仅覆盖基础单服务项。为避免丢失配置，请保留 YAML 模式编辑。";
      }
    };

    let syncingYamlFromForm = false;
    let pendingTargetMode = "form";

    const setMode = (nextMode, { forceReset = false } = {}) => {
      const target = nextMode === "form" ? "form" : (nextMode === "split" ? "split" : "yaml");
      const codeCol = document.querySelector("#create-code-column");
      if (target === "yaml") {
        mode = "yaml";
        if (warningBox) warningBox.hidden = true;
        if (formPane) formPane.hidden = true;
        if (yamlPane) yamlPane.hidden = false;
        if (codeCol) codeCol.hidden = false;
        updateModeButtons();
        if (window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(composeInput);
        return;
      }

      const parsed = yamlToForm(composeInput.value);
      if (!parsed.supported && !forceReset) {
        pendingTargetMode = target;
        updateWarningCopy(parsed.unsupportedKeys);
        if (warningBox) warningBox.hidden = false;
        mode = "yaml";
        if (formPane) formPane.hidden = true;
        if (yamlPane) yamlPane.hidden = false;
        if (codeCol) codeCol.hidden = false;
        updateModeButtons();
        return;
      }
      if (warningBox) warningBox.hidden = true;
      fillFormState(parsed.state);
      mode = target;
      if (formPane) formPane.hidden = false;
      if (yamlPane) yamlPane.hidden = target === "form";
      if (codeCol) codeCol.hidden = target === "form";
      updateModeButtons();
      if (target === "split" && window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(composeInput);
    };

    modeSwitch.addEventListener("click", (event) => {
      const btn = event.target.closest("[data-create-mode]");
      if (!btn) return;
      setMode(btn.dataset.createMode);
    });
    warningResetBtn?.addEventListener("click", () => {
      setMode(pendingTargetMode || "form", { forceReset: true });
      syncFormToYaml();
    });
    warningBackBtn?.addEventListener("click", () => {
      if (warningBox) warningBox.hidden = true;
      setMode("yaml");
    });

    serviceInput?.addEventListener("input", syncFormToYaml);
    imageInput?.addEventListener("input", syncFormToYaml);
    restartSelect?.addEventListener("change", syncFormToYaml);
    addPortBtn?.addEventListener("click", () => addPairRow(portsList, "port"));
    addVolumeBtn?.addEventListener("click", () => addPairRow(volumesList, "volume"));
    addEnvBtn?.addEventListener("click", () => addPairRow(envList, "env"));
    composeInput?.addEventListener("input", () => {
      if (mode === "split" && !syncingYamlFromForm) {
        const parsed = yamlToForm(composeInput.value);
        if (parsed.supported) fillFormState(parsed.state);
      }
    });
    envInput?.addEventListener("input", () => {
      if ((mode === "form" || mode === "split") && !syncingEnv) {
        fillEnvFromTextarea();
      }
    });

    return {
      setMode,
      getMode: () => mode,
      reset() {
        if (warningBox) warningBox.hidden = true;
        preservedEnvComments = [];
        if (portsList) portsList.replaceChildren();
        if (volumesList) volumesList.replaceChildren();
        if (envList) envList.replaceChildren();
        setMode("yaml");
      },
      syncFromYaml() {
        if (mode === "form" || mode === "split") {
          const parsed = yamlToForm(composeInput.value);
          if (parsed.supported) fillFormState(parsed.state);
          else setMode("yaml");
        }
      },
    };
  };

  window.DockerAppComposeForm = {
    formToYaml,
    yamlToForm,
    stripEnvValuesToKeys,
    formatEnvPlaceholders,
    parseEnvForWizard,
    serializeEnvFromWizard,
    mountCreateFormWizard,
  };
})();
