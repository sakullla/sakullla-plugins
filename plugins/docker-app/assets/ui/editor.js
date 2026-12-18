// Modular code editor for docker-app v0.5.0:
// - 6-language syntax highlighting (YAML, ENV, JSON, INI, Shell, Markdown)
// - Synchronized line-number gutter with YAML preflight error-line highlight
// - Ctrl/Cmd+F in-editor Find & Replace toolbar
// - Tab / Shift+Tab block indentation
(() => {
  const escapeHtml = (value) => String(value)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");

  const tok = (name, text) => `<span class="tok-${name}">${escapeHtml(text)}</span>`;
  const tokHtml = (name, html) => `<span class="tok-${name}">${html}</span>`;

  const splitInlineComment = (text) => {
    let quote = "";
    for (let index = 0; index < text.length; index += 1) {
      const ch = text[index];
      if (quote) {
        if (ch === "\\" && quote === "\"") { index += 1; continue; }
        if (ch === quote) quote = "";
        continue;
      }
      if (ch === "\"" || ch === "'") { quote = ch; continue; }
      if (ch === "#" && (index === 0 || /\s/.test(text[index - 1]))) {
        return [text.slice(0, index), text.slice(index)];
      }
    }
    return [text, ""];
  };

  const highlightInterp = (text) => escapeHtml(text).replace(
    /\$\{[^}]+\}|\$[A-Za-z_][A-Za-z0-9_]*/g,
    (match) => `<span class="tok-interp">${match}</span>`,
  );

  const highlightScalar = (value) => {
    const [head, comment] = splitInlineComment(value);
    const match = head.match(/^(\s*)(.*?)(\s*)$/);
    const lead = match ? match[1] : "";
    const core = match ? match[2] : head;
    const trail = match ? match[3] : "";
    let body = "";
    if (!core) {
      body = "";
    } else if (/^(".*"|'.*')$/.test(core)) {
      body = tokHtml("string", highlightInterp(core));
    } else if (/^(true|false|yes|no|on|off|null|~)$/i.test(core)) {
      body = tok("keyword", core);
    } else if (/^[+-]?(?:\d+\.?\d*|\.\d+)$/.test(core)) {
      body = tok("number", core);
    } else if (/^[|>&*]/.test(core)) {
      body = tok("punct", core);
    } else if (/^[\[{].*[\]}]$/.test(core)) {
      body = tokHtml("punct", highlightInterp(core));
    } else if (/^\d+:\d+(?:\/\w+)?$/.test(core)) {
      body = tok("number", core);
    } else {
      body = tokHtml("value", highlightInterp(core));
    }
    return `${escapeHtml(lead)}${body}${escapeHtml(trail)}${comment ? tok("comment", comment) : ""}`;
  };

  const highlightYamlLine = (line) => {
    if (!line) return "";
    if (/^\s*#/.test(line)) return tok("comment", line);
    if (/^\s*(?:---|\.\.\.)\s*$/.test(line)) return tok("punct", line);
    const listKey = line.match(/^(\s*)(-)(\s+)([A-Za-z0-9_.-]+|"[^"]+"|'[^']+')(:)(.*)$/);
    if (listKey) {
      return `${escapeHtml(listKey[1])}${tok("punct", listKey[2])}${escapeHtml(listKey[3])}${tok("key", listKey[4])}${tok("punct", listKey[5])}${highlightScalar(listKey[6])}`;
    }
    const listItem = line.match(/^(\s*)(-)(\s+)(.*)$/);
    if (listItem) {
      return `${escapeHtml(listItem[1])}${tok("punct", listItem[2])}${escapeHtml(listItem[3])}${highlightScalar(listItem[4])}`;
    }
    const pair = line.match(/^(\s*)([A-Za-z0-9_.-]+|"[^"]+"|'[^']+')(:)(.*)$/);
    if (pair) {
      return `${escapeHtml(pair[1])}${tok("key", pair[2])}${tok("punct", pair[3])}${highlightScalar(pair[4])}`;
    }
    const anchor = line.match(/^(\s*)(&|\*)([A-Za-z0-9_.-]+)(.*)$/);
    if (anchor) {
      return `${escapeHtml(anchor[1])}${tok("interp", anchor[2] + anchor[3])}${highlightScalar(anchor[4])}`;
    }
    return highlightScalar(line);
  };

  const highlightYaml = (source) => String(source || "").split("\n").map(highlightYamlLine).join("\n");

  const highlightEnvLine = (line) => {
    if (!line) return "";
    if (/^\s*#/.test(line)) return tok("comment", line);
    const pair = line.match(/^(\s*)(export\s+)?([A-Za-z_][A-Za-z0-9_.]*)(\s*)(=)(.*)$/);
    if (!pair) return highlightInterp(line);
    const [, indent, exp, key, space, eq, rest] = pair;
    const [head, comment] = splitInlineComment(rest);
    const val = /^\s*(".*"|'.*')\s*$/.test(head)
      ? tokHtml("string", highlightInterp(head))
      : tokHtml("value", highlightInterp(head));
    return `${escapeHtml(indent)}${exp ? tok("keyword", exp) : ""}${tok("key", key)}${escapeHtml(space)}${tok("punct", eq)}${val}${comment ? tok("comment", comment) : ""}`;
  };

  const highlightEnv = (source) => String(source || "").split("\n").map(highlightEnvLine).join("\n");

  const highlightJson = (source) => {
    const text = String(source || "");
    const re = /"(?:\\.|[^"\\])*"(?=\s*:)|"(?:\\.|[^"\\])*"|\b(?:true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|[{}[\]:,]/g;
    let out = "";
    let last = 0;
    let match;
    while ((match = re.exec(text)) !== null) {
      if (match.index > last) out += escapeHtml(text.slice(last, match.index));
      const piece = match[0];
      const next = text.slice(re.lastIndex);
      if (piece[0] === "\"") {
        out += tok(/^\s*:/.test(next) ? "key" : "string", piece);
      } else if (/^(true|false|null)$/.test(piece)) {
        out += tok("keyword", piece);
      } else if (/^[{}\[\]:,]$/.test(piece)) {
        out += tok("punct", piece);
      } else {
        out += tok("number", piece);
      }
      last = re.lastIndex;
    }
    if (last < text.length) out += escapeHtml(text.slice(last));
    return out;
  };

  const splitIniInlineComment = (text) => {
    let quote = "";
    for (let index = 0; index < text.length; index += 1) {
      const ch = text[index];
      if (quote) {
        if (ch === "\\" && quote === "\"") { index += 1; continue; }
        if (ch === quote) quote = "";
        continue;
      }
      if (ch === "\"" || ch === "'") { quote = ch; continue; }
      if ((ch === "#" || ch === ";") && (index === 0 || /\s/.test(text[index - 1]))) {
        return [text.slice(0, index), text.slice(index)];
      }
    }
    return [text, ""];
  };

  const highlightIniLine = (line) => {
    if (!line) return "";
    if (/^\s*[#;]/.test(line)) return tok("comment", line);
    const section = line.match(/^(\s*)(\[[^\]]+\])(.*)$/);
    if (section) {
      const [, indent, head, tail] = section;
      const [rest, comment] = splitIniInlineComment(tail);
      return `${escapeHtml(indent)}${tok("key", head)}${escapeHtml(rest)}${comment ? tok("comment", comment) : ""}`;
    }
    const pair = line.match(/^(\s*)([^=:\s][^=:]*)(\s*)([=:])(.*)$/);
    if (pair) {
      const [, indent, key, space, sep, rest] = pair;
      const [head, comment] = splitIniInlineComment(rest);
      const match = head.match(/^(\s*)(.*?)(\s*)$/);
      const lead = match ? match[1] : "";
      const core = match ? match[2] : head;
      const trail = match ? match[3] : "";
      let value = "";
      if (!core) value = "";
      else if (/^(".*"|'.*')$/.test(core)) value = tok("string", core);
      else if (/^(true|false|yes|no|on|off)$/i.test(core)) value = tok("keyword", core);
      else if (/^[+-]?(?:\d+\.?\d*|\.\d+)$/.test(core)) value = tok("number", core);
      else value = tokHtml("value", highlightInterp(core));
      return `${escapeHtml(indent)}${tok("key", key)}${escapeHtml(space)}${tok("punct", sep)}${escapeHtml(lead)}${value}${escapeHtml(trail)}${comment ? tok("comment", comment) : ""}`;
    }
    return escapeHtml(line);
  };

  const highlightIni = (source) => String(source || "").split("\n").map(highlightIniLine).join("\n");

  const highlightShellVars = (text) => escapeHtml(text).replace(
    /\$\{[^}]+\}|\$[A-Za-z_][A-Za-z0-9_]*|\$[0-9@*#?$!-]/g,
    (match) => `<span class="tok-interp">${match}</span>`,
  );

  const highlightShellLine = (line) => {
    if (!line) return "";
    if (/^\s*#/.test(line)) return tok("comment", line);
    const [head, comment] = splitInlineComment(line);
    const re = /"(?:\\.|[^"\\])*"|'[^']*'|`[^`]*`|\b(?:if|then|else|elif|fi|for|in|do|done|while|until|case|esac|function|return|exit|export|local|readonly|set|unset|shift)\b|\b[A-Za-z_][A-Za-z0-9_]*(?==)|--?[A-Za-z0-9-]+|\|\||&&|[|&;<>()]/g;
    let out = "";
    let last = 0;
    let match;
    while ((match = re.exec(head)) !== null) {
      if (match.index > last) out += highlightShellVars(head.slice(last, match.index));
      const piece = match[0];
      if (piece[0] === "'") out += tok("string", piece);
      else if (piece[0] === "\"" || piece[0] === "`") out += tokHtml("string", highlightShellVars(piece));
      else if (/^--?[A-Za-z0-9-]+$/.test(piece)) out += tok("interp", piece);
      else if (/^(?:\|\||&&|[|&;<>()])$/.test(piece)) out += tok("punct", piece);
      else if (/^(?:if|then|else|elif|fi|for|in|do|done|while|until|case|esac|function|return|exit|export|local|readonly|set|unset|shift)$/.test(piece)) out += tok("keyword", piece);
      else out += tok("key", piece);
      last = re.lastIndex;
    }
    if (last < head.length) out += highlightShellVars(head.slice(last));
    return `${out}${comment ? tok("comment", comment) : ""}`;
  };

  const highlightShell = (source) => String(source || "").split("\n").map(highlightShellLine).join("\n");

  const highlightMarkdownInline = (text) => {
    const re = /`[^`]+`|\[[^\]]+\]\([^)]+\)|\*\*[^*]+\*\*|__[^_]+__/g;
    let out = "";
    let last = 0;
    let match;
    while ((match = re.exec(text)) !== null) {
      if (match.index > last) out += escapeHtml(text.slice(last, match.index));
      const piece = match[0];
      if (piece[0] === "`") out += tok("string", piece);
      else if (piece[0] === "[") out += tok("interp", piece);
      else out += tok("key", piece);
      last = re.lastIndex;
    }
    if (last < text.length) out += escapeHtml(text.slice(last));
    return out;
  };

  const highlightMarkdown = (source) => {
    let fenced = false;
    return String(source || "").split("\n").map((line) => {
      if (/^\s*```/.test(line)) {
        fenced = !fenced;
        return tok("punct", line);
      }
      if (fenced) return tok("string", line);
      if (/^\s*#{1,6}\s/.test(line)) return tok("key", line);
      if (/^\s*(?:[-*_]\s*){3,}$/.test(line)) return tok("punct", line);
      const quote = line.match(/^(\s*>+\s?)(.*)$/);
      if (quote) return `${tok("punct", quote[1])}${tok("comment", quote[2])}`;
      const list = line.match(/^(\s*(?:[-*+]|\d+\.)\s+)(.*)$/);
      if (list) return `${tok("punct", list[1])}${highlightMarkdownInline(list[2])}`;
      return highlightMarkdownInline(line);
    }).join("\n");
  };

  const highlighterFor = (lang) => {
    if (lang === "env") return highlightEnv;
    if (lang === "yaml") return highlightYaml;
    if (lang === "json") return highlightJson;
    if (lang === "ini") return highlightIni;
    if (lang === "shell") return highlightShell;
    if (lang === "markdown") return highlightMarkdown;
    return (source) => escapeHtml(source);
  };

  const CODE_INDENT = "  ";

  const ensureGutter = (wrap) => {
    if (!wrap) return null;
    let gutter = wrap.querySelector(".code-editor__gutter");
    if (!gutter) {
      gutter = document.createElement("div");
      gutter.className = "code-editor__gutter";
      gutter.setAttribute("aria-hidden", "true");
      wrap.prepend(gutter);
      wrap.classList.add("code-editor--gutter");
    }
    return gutter;
  };

  const paintGutter = (wrap, textarea) => {
    const gutter = ensureGutter(wrap);
    if (!gutter || !textarea) return;
    const rawValue = String(textarea.value || "");
    const errorLine = Number(wrap.dataset.errorLine || 0);
    const isEmptyPlaceholder = rawValue.length === 0 && errorLine <= 0;
    wrap.classList.toggle("code-editor--empty", isEmptyPlaceholder);
    if (isEmptyPlaceholder) {
      if (gutter.dataset.lines !== "0" || gutter.dataset.errorLine !== "0") {
        gutter.dataset.lines = "0";
        gutter.dataset.errorLine = "0";
        gutter.innerHTML = "";
      }
    } else {
      const lineCount = Math.max(1, rawValue.split("\n").length);
      if (gutter.dataset.lines !== String(lineCount) || gutter.dataset.errorLine !== String(errorLine)) {
        gutter.dataset.lines = String(lineCount);
        gutter.dataset.errorLine = String(errorLine);
        const parts = [];
        for (let i = 1; i <= lineCount; i += 1) {
          if (i === errorLine) {
            parts.push(`<span class="code-editor__ln is-error" data-line="${i}">${i}</span>`);
          } else {
            parts.push(`<span class="code-editor__ln">${i}</span>`);
          }
        }
        gutter.innerHTML = parts.join("");
      }
    }
    const targetHeight = textarea.offsetHeight;
    gutter.style.height = targetHeight > 0 ? `${targetHeight}px` : "";
    gutter.scrollTop = textarea.scrollTop;
  };

  const paintCodeEditor = (textarea) => {
    const wrap = textarea && textarea.closest(".code-editor");
    const layer = wrap ? wrap.querySelector(".code-editor__highlight") : null;
    if (!textarea || !layer) return;
    const lang = highlighterFor(wrap.dataset.lang);
    const errorLine = Number(wrap.dataset.errorLine || 0);
    const highlighted = lang(textarea.value);
    if (errorLine > 0) {
      const lines = highlighted.split("\n");
      const idx = errorLine - 1;
      if (idx >= 0 && idx < lines.length) {
        lines[idx] = `<span class="code-editor__error-line">${lines[idx] || " "}</span>`;
      }
      layer.innerHTML = `${lines.join("\n")}\n`;
    } else {
      layer.innerHTML = `${highlighted}\n`;
    }
    layer.scrollTop = textarea.scrollTop;
    layer.scrollLeft = textarea.scrollLeft;
    paintGutter(wrap, textarea);
  };

  const setEditorErrorLine = (textarea, lineNumber) => {
    const wrap = textarea && textarea.closest(".code-editor");
    if (!wrap) return;
    const num = Number(lineNumber) > 0 ? Math.floor(Number(lineNumber)) : 0;
    if (num > 0) wrap.dataset.errorLine = String(num);
    else delete wrap.dataset.errorLine;
    paintCodeEditor(textarea);
  };

  const indentCodeEditor = (textarea, unindent) => {
    const value = textarea.value;
    const start = textarea.selectionStart;
    const end = textarea.selectionEnd;
    if (start !== end || unindent) {
      const lineStart = value.lastIndexOf("\n", start - 1) + 1;
      const rangeEnd = end > start && value[end - 1] === "\n" ? end - 1 : end;
      const lineEnd = value.indexOf("\n", rangeEnd);
      const blockEnd = lineEnd === -1 ? value.length : lineEnd;
      const lines = value.slice(lineStart, blockEnd).split("\n");
      let deltaStart = 0;
      let deltaEnd = 0;
      const next = lines.map((line, index) => {
        if (unindent) {
          const cut = line.startsWith(CODE_INDENT) ? CODE_INDENT.length : line.startsWith(" ") ? 1 : 0;
          if (index === 0) deltaStart = -cut;
          deltaEnd -= cut;
          return line.slice(cut);
        }
        if (index === 0) deltaStart = CODE_INDENT.length;
        deltaEnd += CODE_INDENT.length;
        return CODE_INDENT + line;
      }).join("\n");
      textarea.value = value.slice(0, lineStart) + next + value.slice(blockEnd);
      textarea.setSelectionRange(Math.max(lineStart, start + deltaStart), Math.max(lineStart, end + deltaEnd));
    } else {
      textarea.value = value.slice(0, start) + CODE_INDENT + value.slice(end);
      const caret = start + CODE_INDENT.length;
      textarea.setSelectionRange(caret, caret);
    }
    textarea.dispatchEvent(new Event("input", { bubbles: true }));
  };

  // In-editor Find & Replace bar (Ctrl/Cmd+F)
  const findAllIndices = (text, query) => {
    if (!query) return [];
    const hay = String(text || "").toLowerCase();
    const needle = String(query).toLowerCase();
    const hits = [];
    let pos = 0;
    while (pos <= hay.length - needle.length) {
      const found = hay.indexOf(needle, pos);
      if (found < 0) break;
      hits.push(found);
      pos = found + Math.max(1, needle.length);
    }
    return hits;
  };

  const ensureFindBar = (textarea) => {
    const host = textarea.closest(".editor-card") || textarea.closest(".files-text-pane") || textarea.closest(".code-editor")?.parentElement;
    if (!host) return null;
    let bar = host.querySelector(":scope > .code-editor__findbar");
    if (bar) return bar;

    bar = document.createElement("div");
    bar.className = "code-editor__findbar";
    bar.dataset.editorFindbar = "true";
    bar.setAttribute("role", "region");
    bar.setAttribute("aria-label", "查找与替换");
    bar.hidden = true;

    const findInput = document.createElement("input");
    findInput.type = "search";
    findInput.className = "ui-input code-editor__find-input";
    findInput.placeholder = "查找内容…";
    findInput.setAttribute("aria-label", "查找内容…");
    findInput.autocomplete = "off";
    findInput.spellcheck = false;

    const replaceInput = document.createElement("input");
    replaceInput.type = "text";
    replaceInput.className = "ui-input code-editor__replace-input";
    replaceInput.placeholder = "替换为…";
    replaceInput.setAttribute("aria-label", "替换为…");
    replaceInput.autocomplete = "off";
    replaceInput.spellcheck = false;

    const countEl = document.createElement("span");
    countEl.className = "code-editor__find-count";
    countEl.setAttribute("role", "status");

    const prevBtn = document.createElement("button");
    prevBtn.type = "button";
    prevBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    prevBtn.dataset.findAction = "prev";
    prevBtn.textContent = "上一条";

    const nextBtn = document.createElement("button");
    nextBtn.type = "button";
    nextBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    nextBtn.dataset.findAction = "next";
    nextBtn.textContent = "下一条";

    const replaceBtn = document.createElement("button");
    replaceBtn.type = "button";
    replaceBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    replaceBtn.dataset.findAction = "replace";
    replaceBtn.textContent = "替换";

    const replaceAllBtn = document.createElement("button");
    replaceAllBtn.type = "button";
    replaceAllBtn.className = "ui-btn ui-btn--secondary ui-btn--sm";
    replaceAllBtn.dataset.findAction = "replace-all";
    replaceAllBtn.textContent = "全部替换";

    const closeBtn = document.createElement("button");
    closeBtn.type = "button";
    closeBtn.className = "ui-btn ui-btn--ghost ui-btn--sm";
    closeBtn.dataset.findAction = "close";
    closeBtn.setAttribute("aria-label", "关闭查找栏");
    closeBtn.textContent = "关闭";

    const searchRow = document.createElement("div");
    searchRow.className = "code-editor__findrow code-editor__findrow--search";
    const searchActions = document.createElement("div");
    searchActions.className = "code-editor__findactions";
    searchActions.append(prevBtn, nextBtn, closeBtn);
    searchRow.append(findInput, countEl, searchActions);

    const replaceRow = document.createElement("div");
    replaceRow.className = "code-editor__findrow code-editor__findrow--replace";
    const replaceActions = document.createElement("div");
    replaceActions.className = "code-editor__findactions";
    replaceActions.append(replaceBtn, replaceAllBtn);
    replaceRow.append(replaceInput, replaceActions);

    bar.append(searchRow, replaceRow);

    const cardBar = host.querySelector(":scope > .editor-card__bar");
    if (cardBar) cardBar.after(bar);
    else host.prepend(bar);

    let activeIdx = -1;
    let currentHits = [];

    const scrollToSelection = (index) => {
      const before = textarea.value.slice(0, index);
      const lineNum = before.split("\n").length;
      const lineHeight = parseFloat(getComputedStyle(textarea).lineHeight) || 20;
      const targetTop = Math.max(0, (lineNum - 3) * lineHeight);
      textarea.scrollTop = targetTop;
      paintCodeEditor(textarea);
    };

    const syncMatches = (selectFirst = false) => {
      const q = findInput.value;
      currentHits = findAllIndices(textarea.value, q);
      if (!q) {
        activeIdx = -1;
        countEl.textContent = "";
        return;
      }
      if (!currentHits.length) {
        activeIdx = -1;
        countEl.textContent = "0 / 0";
        return;
      }
      if (selectFirst || activeIdx < 0 || activeIdx >= currentHits.length) {
        activeIdx = 0;
      }
      countEl.textContent = `匹配 ${activeIdx + 1} / ${currentHits.length}`;
    };

    const jump = (delta, { keepFocus = false } = {}) => {
      const q = findInput.value;
      currentHits = findAllIndices(textarea.value, q);
      if (!currentHits.length) {
        activeIdx = -1;
        countEl.textContent = q ? "0 / 0" : "";
        return;
      }
      activeIdx = (activeIdx + delta + currentHits.length) % currentHits.length;
      const pos = currentHits[activeIdx];
      if (!keepFocus) textarea.focus();
      textarea.setSelectionRange(pos, pos + q.length);
      scrollToSelection(pos);
      countEl.textContent = `匹配 ${activeIdx + 1} / ${currentHits.length}`;
    };

    const replaceCurrent = () => {
      const q = findInput.value;
      if (!q) return;
      currentHits = findAllIndices(textarea.value, q);
      if (!currentHits.length) {
        countEl.textContent = "0 / 0";
        return;
      }
      if (activeIdx < 0 || activeIdx >= currentHits.length) activeIdx = 0;
      const pos = currentHits[activeIdx];
      const replacement = replaceInput.value;
      textarea.value = textarea.value.slice(0, pos) + replacement + textarea.value.slice(pos + q.length);
      textarea.dispatchEvent(new Event("input", { bubbles: true }));
      textarea.setSelectionRange(pos, pos + replacement.length);
      scrollToSelection(pos);
      syncMatches(false);
    };

    const replaceAll = () => {
      const q = findInput.value;
      if (!q) return;
      const hits = findAllIndices(textarea.value, q);
      if (!hits.length) {
        countEl.textContent = "0 / 0";
        return;
      }
      const replacement = replaceInput.value;
      let out = "";
      let last = 0;
      hits.forEach((pos) => {
        out += textarea.value.slice(last, pos) + replacement;
        last = pos + q.length;
      });
      out += textarea.value.slice(last);
      textarea.value = out;
      textarea.dispatchEvent(new Event("input", { bubbles: true }));
      syncMatches(true);
      countEl.textContent = `已替换 ${hits.length} 处`;
    };

    const closeBar = () => {
      bar.hidden = true;
      textarea.focus();
    };

    findInput.addEventListener("input", () => syncMatches(true));
    findInput.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
        jump(event.shiftKey ? -1 : 1, { keepFocus: true });
      } else if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeBar();
      }
    });
    replaceInput.addEventListener("keydown", (event) => {
      if (event.key === "Enter") {
        event.preventDefault();
        replaceCurrent();
      } else if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeBar();
      }
    });
    bar.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        event.preventDefault();
        event.stopPropagation();
        closeBar();
      }
    });
    prevBtn.addEventListener("click", () => jump(-1, { keepFocus: true }));
    nextBtn.addEventListener("click", () => jump(1, { keepFocus: true }));
    replaceBtn.addEventListener("click", replaceCurrent);
    replaceAllBtn.addEventListener("click", replaceAll);
    closeBtn.addEventListener("click", closeBar);

    bar._openFind = (seed = "") => {
      bar.hidden = false;
      if (seed) findInput.value = seed;
      syncMatches(true);
      findInput.focus();
      findInput.select();
    };
    return bar;
  };

  const openFindBar = (textarea) => {
    if (!textarea) return;
    const bar = ensureFindBar(textarea);
    if (!bar || typeof bar._openFind !== "function") return;
    const selected = textarea.selectionEnd > textarea.selectionStart
      ? textarea.value.slice(textarea.selectionStart, textarea.selectionEnd)
      : "";
    const seed = selected && !selected.includes("\n") && selected.length <= 120 ? selected : "";
    bar._openFind(seed);
  };

  const mountCodeEditor = (textarea) => {
    if (!textarea) return;
    const wrap = textarea.closest(".code-editor");
    if (!wrap) return;
    ensureGutter(wrap);
    if (textarea.dataset.codeEditorMounted === "true") {
      paintCodeEditor(textarea);
      return;
    }
    textarea.dataset.codeEditorMounted = "true";
    textarea.addEventListener("input", () => {
      if (wrap.dataset.errorLine) delete wrap.dataset.errorLine;
      paintCodeEditor(textarea);
    });
    textarea.addEventListener("scroll", () => paintCodeEditor(textarea));
    textarea.addEventListener("keydown", (event) => {
      if (event.isComposing) return;
      if ((event.ctrlKey || event.metaKey) && !event.altKey && (event.key === "f" || event.key === "F")) {
        event.preventDefault();
        openFindBar(textarea);
        return;
      }
      if (event.key !== "Tab" || event.ctrlKey || event.metaKey || event.altKey) return;
      event.preventDefault();
      indentCodeEditor(textarea, event.shiftKey);
    });
    if (typeof ResizeObserver === "function") {
      new ResizeObserver(() => paintCodeEditor(textarea)).observe(textarea);
    }
    paintCodeEditor(textarea);
  };

  window.DockerAppEditor = {
    escapeHtml,
    highlighterFor,
    paintCodeEditor,
    setEditorErrorLine,
    indentCodeEditor,
    openFindBar,
    mountCodeEditor,
  };
})();
