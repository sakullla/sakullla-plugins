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
      composeInput,
      onSyncYaml,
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

    const addPairRow = (container, kind, initial = { host: "", container: "" }) => {
      const row = document.createElement("div");
      row.className = "wizard-pair-row";
      row.dataset.wizardPair = kind;

      const hostInput = document.createElement("input");
      hostInput.type = "text";
      hostInput.className = "ui-input";
      hostInput.name = `wizard_${kind}_host`;
      hostInput.autocomplete = "off";
      hostInput.spellcheck = false;
      hostInput.value = initial.host || "";
      hostInput.placeholder = kind === "port" ? "8080" : "./data";
      hostInput.setAttribute("aria-label", kind === "port" ? "宿主机端口" : "宿主机相对路径");

      const sep = document.createElement("span");
      sep.className = "wizard-pair-sep";
      sep.textContent = ":";
      sep.setAttribute("aria-hidden", "true");

      const targetInput = document.createElement("input");
      targetInput.type = "text";
      targetInput.className = "ui-input";
      targetInput.name = `wizard_${kind}_target`;
      targetInput.autocomplete = "off";
      targetInput.spellcheck = false;
      targetInput.value = initial.container || "";
      targetInput.placeholder = kind === "port" ? "80" : "/app/data";
      targetInput.setAttribute("aria-label", kind === "port" ? "容器端口" : "容器内路径");

      const removeBtn = document.createElement("button");
      removeBtn.type = "button";
      removeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
      removeBtn.textContent = "删除";
      removeBtn.addEventListener("click", () => {
        row.remove();
        syncFormToYaml();
      });

      hostInput.addEventListener("input", syncFormToYaml);
      targetInput.addEventListener("input", syncFormToYaml);
      row.append(hostInput, sep, targetInput, removeBtn);
      container.append(row);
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

    const fillFormState = (state) => {
      if (serviceInput) serviceInput.value = state.service || "web";
      if (imageInput) imageInput.value = state.image || "";
      if (restartSelect) restartSelect.value = state.restart || "unless-stopped";
      if (portsList) {
        portsList.replaceChildren();
        (state.ports || []).forEach((p) => addPairRow(portsList, "port", p));
      }
      if (volumesList) {
        volumesList.replaceChildren();
        (state.volumes || []).forEach((v) => addPairRow(volumesList, "volume", v));
      }
    };

    const syncFormToYaml = () => {
      if (mode !== "form") return;
      const yaml = formToYaml(readFormState());
      composeInput.value = yaml;
      if (typeof onSyncYaml === "function") onSyncYaml(yaml);
    };

    const updateModeButtons = () => {
      modeSwitch.querySelectorAll("[data-create-mode]").forEach((btn) => {
        btn.setAttribute("aria-pressed", String(btn.dataset.createMode === mode));
      });
    };

    const setMode = (nextMode, { forceReset = false } = {}) => {
      const target = nextMode === "form" ? "form" : "yaml";
      if (target === "yaml") {
        mode = "yaml";
        if (warningBox) warningBox.hidden = true;
        if (formPane) formPane.hidden = true;
        if (yamlPane) yamlPane.hidden = false;
        updateModeButtons();
        if (window.DockerAppEditor) window.DockerAppEditor.paintCodeEditor(composeInput);
        return;
      }

      const parsed = yamlToForm(composeInput.value);
      if (!parsed.supported && !forceReset) {
        if (warningBox) warningBox.hidden = false;
        mode = "yaml";
        updateModeButtons();
        return;
      }
      if (warningBox) warningBox.hidden = true;
      fillFormState(parsed.state);
      mode = "form";
      if (formPane) formPane.hidden = false;
      if (yamlPane) yamlPane.hidden = true;
      updateModeButtons();
    };

    modeSwitch.addEventListener("click", (event) => {
      const btn = event.target.closest("[data-create-mode]");
      if (!btn) return;
      setMode(btn.dataset.createMode);
    });
    warningResetBtn?.addEventListener("click", () => {
      setMode("form", { forceReset: true });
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

    return {
      setMode,
      getMode: () => mode,
      reset() {
        if (warningBox) warningBox.hidden = true;
        setMode("yaml");
      },
      syncFromYaml() {
        if (mode === "form") {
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
    mountCreateFormWizard,
  };
})();
