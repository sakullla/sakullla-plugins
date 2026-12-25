import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdir, mkdtemp, writeFile, readFile, readdir } from "node:fs/promises";
import { join } from "node:path";
import { setTimeout as delay } from "node:timers/promises";

const sha256 = (bytes) => createHash("sha256").update(bytes).digest("hex");

export async function runResources({page,test,navigate,hold,state,v050,capture,eventually,outputDir}) {
  await mkdir(outputDir,{recursive:true});
  const downloads = await mkdtemp(join(outputDir,"downloads-"));
  await page.send("Browser.setDownloadBehavior",{behavior:"allow",downloadPath:downloads});
  await page.send("Page.setInterceptFileChooserDialog",{enabled:true});
  const text = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).textContent`);
  const value = (selector) => page.evaluate(`document.querySelector(${JSON.stringify(selector)}).value`);
  const idle = () => eventually(() => page.evaluate(`!document.querySelector('[data-scope-busy="true"], [data-app-busy="true"]')`),"controls restored");
  const status = (kind) => eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === ${JSON.stringify(kind)}`),`${kind} feedback`);
  const fill = async (selector,content) => {
    await page.evaluate(`document.querySelector(${JSON.stringify(selector)}).scrollIntoView({ block: "center" })`);
    await page.click(selector);
    await page.evaluate(`(() => {const el=document.querySelector(${JSON.stringify(selector)}); if (document.activeElement !== el) el.focus();})()`);
    await page.evaluate("document.activeElement.select()");
    await page.send("Input.insertText",{text:content});
  };
  const choose = (selector,selected) => page.evaluate(`(() => {const input=document.querySelector(${JSON.stringify(selector)});input.value=${JSON.stringify(selected)};input.dispatchEvent(new Event('change',{bubbles:true}));})()`);
  const close = async (yes) => {
    await page.waitVisible("#confirm-dialog"); await page.click(yes ? "#confirm-ok" : "#confirm-cancel");
    await eventually(async () => !(await page.visible("#confirm-dialog")),"dialog closed");
    await page.evaluate("new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))");
  };
  const reset = async (section = "files", id = "alpha", configure = () => {}) => {
    state.reset(); configure();
    await navigate("?agent_id=node-a"); await page.waitVisible(`[data-id="${id}"]`);
    await page.click(`[data-id="${id}"] [data-action="detail"]`); await page.waitVisible("#app-detail");
    await page.click(`#detail-nav [data-section="${section}"]`);
    await page.waitVisible(`#detail-${section}`);
    if (section === "files") await page.waitVisible('[data-path="docs"]');
  };
  const file = (path) => `[data-path="${path}"] .files-name`;
  const rowAction = (path, action) => `[data-path="${path}"] [data-file-action="${action}"]`;
  const fileWrites = () => state.calls.filter((call) => call.action === "files" && ["write","mkdir","delete","rename","upload-init","upload-chunk","upload-commit","upload-abort"].includes(call.body.action));
  const ruleWrites = () => state.calls.filter((call) => call.action.startsWith("http-rule"));
  const attach = async (paths, selector = "[data-files-input]") => {
    const root = await page.send("DOM.getDocument",{});
    const input = await page.send("DOM.querySelector",{nodeId:root.root.nodeId,selector});
    await page.send("DOM.setFileInputFiles",{nodeId:input.nodeId,files:Array.isArray(paths) ? paths : [paths]});
  };

  await test("files show Compose mount shortcuts, directory-first sort, internal filtering, direct-click editor and multi-language highlight", async () => {
    await reset();
    // Internal dirs/files are filtered out; directories sort before files; mod_time renders.
    const listing = await page.evaluate(`Array.from(document.querySelectorAll('#files-list li')).map((li) => ({
      path: li.dataset.path,
      kind: li.dataset.kind,
      mtime: li.querySelector('.files-mtime')?.textContent || '',
    }))`);
    assert.equal(listing[0].path, "docs", "directories sort before files");
    assert.equal(listing[0].kind, "dir");
    assert.ok(listing[0].mtime.includes("2026-10-22"), `mod_time is rendered: ${listing[0].mtime}`);
    const listedPaths = listing.map((item) => item.path);
    for (const hidden of ["backups", "backup-staging", ".nre-used-images", ".nre-upload-tmp"]) {
      assert.equal(listedPaths.includes(hidden), false, `internal entry ${hidden} must be filtered out`);
    }
    // Compose mount shortcut strip displays clickable relative mounts and named/host boundary badges.
    assert.ok(await page.visible('#files-mounts .files-mount-chip--relative[data-mount-path="docs"]'));
    assert.ok(await page.visible('#files-mounts .files-mount-chip--relative[data-mount-path="compose.yaml"]'));
    assert.match(await text("#files-mounts .files-mount-chip--named"), /pgdata.*命名卷/);
    assert.match(await text("#files-mounts .files-mount-chip--host"), /\/var\/log\/nginx.*宿主机路径/);
    // Clicking relative directory mount shortcut navigates directly into docs/.
    await page.click('#files-mounts [data-mount-path="docs"]');
    await page.waitVisible('[data-path="docs/config.txt"]');
    assert.match(await text("#files-breadcrumb"), /工作区.*docs/);
    // Single-clicking a file directly opens the side-by-side text editor.
    await page.click(file("docs/config.txt"));
    await page.waitVisible("#files-editor");
    assert.equal(await page.visible("#files-text-pane"), true);
    assert.equal(await page.visible("#files-binary-card"), false);
    const panes = await page.evaluate(`(() => {
      const browser = document.querySelector('#files-browser');
      const editor = document.querySelector('#files-editor');
      const box = (node) => node.getBoundingClientRect();
      return {
        browserVisible: Boolean(browser.getClientRects().length),
        browser: [Math.round(box(browser).left), Math.round(box(browser).right)],
        editor: [Math.round(box(editor).left), Math.round(box(editor).right)],
      };
    })()`);
    assert.equal(panes.browserVisible, true, "the directory pane stays visible while editing");
    assert.ok(panes.editor[0] >= panes.browser[1] - 1, `the editor sits beside the directory pane: ${JSON.stringify(panes)}`);
    await fill("#files-editor textarea", "changed text\n");
    await page.click("#files-editor-close"); await close(false);
    assert.equal(await value("#files-editor textarea"), "changed text\n");
    // Expand toggle works on text editor.
    await page.click("#files-editor-expand");
    assert.equal(await page.evaluate(`document.querySelector('#app-files').classList.contains('app-files--expanded') && document.querySelector('#files-editor-expand').getAttribute('aria-pressed') === 'true'`), true);
    await page.click("#files-editor-expand");
    assert.equal(await page.evaluate(`document.querySelector('#app-files').classList.contains('app-files--expanded')`), false);
    // Tab / Shift+Tab indent and Ctrl+S save.
    await page.evaluate(`(() => {
      const node = document.querySelector("#files-editor textarea");
      node.focus();
      node.setSelectionRange(0, 0);
    })()`);
    await page.key("Tab");
    assert.equal((await value("#files-editor textarea")).startsWith("  changed"), true, "Tab indents the file editor");
    await page.key("Tab", { shift: true });
    assert.equal(await value("#files-editor textarea"), "changed text\n");
    await page.key("s", { ctrl: true }); await status("succeeded"); await idle();
    assert.equal(state.files.get("docs/config.txt"), "changed text\n");
    await capture("file-editor", 1440); await capture("file-editor", 375);
    await page.click("#files-editor-close"); await page.waitVisible("#files-browser");
    // Closing refreshes the list asynchronously. Wait for the new row before clicking it.
    await page.waitVisible('#files-status[data-state="ready"]');
    await page.click(rowAction("docs/config.txt", "download"));
    await eventually(async () => { try { return (await readFile(join(downloads, "config.txt"), "utf8")) === "changed text\n"; } catch { return false; } }, "downloaded actual file content");
    // Navigate up and verify search filter + multi-language syntax highlight.
    await page.click("#files-up"); await page.waitVisible('[data-path="root.txt"]');
    assert.equal(await text("#files-breadcrumb"), "工作区");
    await fill("#files-search", "settings");
    assert.equal(await page.visible('[data-path="settings.json"]'), true);
    assert.equal(await page.visible('[data-path="root.txt"]'), false);
    await fill("#files-search", "nonexistent-match");
    assert.equal(await page.visible("#files-no-match"), true);
    await fill("#files-search", "");
    assert.equal(await page.visible("#files-no-match"), false);
    // Clicking a relative file mount shortcut opens the file directly with YAML highlight.
    await page.click('#files-mounts [data-mount-path="compose.yaml"]');
    await eventually(() => text("#files-editor-name").then((n) => n === "compose.yaml"), "mount shortcut opened compose.yaml");
    assert.equal(await page.evaluate(`document.querySelector('#files-text-pane .code-editor').dataset.lang`), "yaml");
    assert.ok(await page.evaluate(`document.querySelectorAll('#files-text-pane .code-editor__highlight .tok-key').length > 0`), "YAML tokens highlighted");
    await page.click(file("settings.json"));
    await eventually(() => text("#files-editor-name").then((n) => n === "settings.json"), "opened settings.json");
    assert.equal(await page.evaluate(`document.querySelector('#files-text-pane .code-editor').dataset.lang`), "json");
    assert.ok(await page.evaluate(`document.querySelectorAll('#files-text-pane .code-editor__highlight .tok-number').length > 0`), "JSON tokens highlighted");
    await page.click(file("script.sh"));
    await eventually(() => text("#files-editor-name").then((n) => n === "script.sh"), "opened script.sh");
    assert.equal(await page.evaluate(`document.querySelector('#files-text-pane .code-editor').dataset.lang`), "shell");
    assert.ok(await page.evaluate(`document.querySelectorAll('#files-text-pane .code-editor__highlight .tok-keyword').length > 0`), "Shell tokens highlighted");
  });

  await test("editing keeps the row selection and the save target on the same file", async () => {
    await reset();
    const composeInitial = state.files.get("compose.yaml");
    await page.click(file("root.txt")); await page.waitVisible("#files-editor");
    assert.equal(await text("#files-editor-name"), "root.txt");
    await fill("#files-editor textarea", "root draft\n");
    // Picking another file while the editor is dirty asks first; cancelling
    // keeps the editor and the row selection on root.txt.
    await page.click(file("compose.yaml")); await page.waitVisible("#confirm-dialog"); await close(false);
    assert.equal(await value("#files-editor textarea"), "root draft\n", "a cancelled switch keeps the draft");
    assert.equal(await page.evaluate(`document.querySelector('[data-path="root.txt"]').getAttribute("aria-selected")`), "true", "the selection follows the editor");
    assert.equal(await page.evaluate(`document.querySelector('[data-path="compose.yaml"]').getAttribute("aria-selected")`), "false", "the abandoned row stays unselected");
    const writes = fileWrites().length;
    await page.click("#files-save"); await eventually(() => fileWrites().length === writes + 1, "one save request"); await idle();
    assert.equal(fileWrites().at(-1).body.path, "root.txt", "the save writes the path the editor opened");
    assert.equal(fileWrites().at(-1).body.content, "root draft\n");
    assert.equal(state.files.get("root.txt"), "root draft\n");
    assert.equal(state.files.get("compose.yaml"), composeInitial, "the other file keeps its own content");
    // Confirming the switch loads compose.yaml into the editor, so the dropped
    // root.txt draft can never be written into it.
    await fill("#files-editor textarea", "dropped root draft\n");
    await page.click(file("compose.yaml")); await close(true);
    await eventually(() => text("#files-editor-name").then((name) => name === "compose.yaml"), "the editor follows the picked file");
    assert.equal(await value("#files-editor textarea"), composeInitial, "the switched editor shows the newly opened file");
    await fill("#files-editor textarea", "services:\n  web:\n    image: nginx:1.28\n");
    const switched = fileWrites().length;
    await page.click("#files-save"); await eventually(() => fileWrites().length === switched + 1, "switched file save"); await idle();
    assert.equal(fileWrites().at(-1).body.path, "compose.yaml", "the save follows the switched editor");
    assert.equal(state.files.get("compose.yaml"), "services:\n  web:\n    image: nginx:1.28\n");
    assert.equal(state.files.get("root.txt"), "root draft\n", "the dropped draft never reaches the other file");
  });

  await test("binary and large files open detail card; inline rename, mkdir, new file and delete keep relative targets", async () => {
    await reset();
    // Binary file opens #files-binary-card and downloads byte-exact bytes.
    await page.click(file("binary.bin")); await page.waitVisible("#files-binary-card");
    assert.equal(await page.visible("#files-text-pane"), false);
    assert.match(await text("#files-binary-badge"), /二进制文件/);
    assert.match(await text("#files-binary-meta"), /binary\.bin.*9 B/);
    await page.click("#files-binary-download");
    const expectedBin = Buffer.from([0x00, 0x62, 0x69, 0x6e, 0x61, 0x72, 0x79, 0xff, 0xfe]);
    await eventually(async () => {
      try { return (await readFile(join(downloads, "binary.bin"))).equals(expectedBin); } catch { return false; }
    }, "binary file downloaded with exact bytes");
    // >1MiB file opens #files-binary-card with large-file badge.
    await page.click(file("large.txt"));
    await eventually(() => text("#files-binary-badge").then((b) => /大文件/.test(b)), "large file detail card shown");
    assert.equal(await page.visible("#files-text-pane"), false);
    await page.click("#files-editor-close");
    // Inline rename/move with validation & collision handling.
    await page.click(rowAction("root.txt", "rename")); await page.waitVisible("#files-rename-dialog");
    await fill("#files-rename-target", "../escape.txt");
    await page.click('#files-rename-form button[type="submit"]');
    assert.match(await text('#files-rename-dialog [data-dialog-feedback]'), /相对路径/);
    await fill("#files-rename-target", "compose.yaml");
    await page.click('#files-rename-form button[type="submit"]');
    await eventually(() => text('#files-rename-dialog [data-dialog-feedback]').then((m) => /已存在/.test(m)), "rename collision reported");
    await fill("#files-rename-target", "docs/moved-root.txt");
    await page.click('#files-rename-form button[type="submit"]');
    await status("succeeded"); await idle();
    assert.equal(state.files.has("root.txt"), false);
    assert.equal(state.files.get("docs/moved-root.txt"), "root text\n");
    // Mkdir, new text file, and inline delete with cancel/Escape/confirm.
    await page.click("#files-mkdir"); await page.waitVisible("#files-mkdir-dialog");
    await fill("#files-mkdir-name", "new-dir"); await page.click('#files-mkdir-form button[type="submit"]');
    await idle(); await page.waitVisible('[data-path="new-dir"]');
    await page.click(file("new-dir")); await eventually(() => page.evaluate(`document.querySelector('#files-status').dataset.state === 'empty'`), "empty directory");
    await page.click("#files-new-text"); await page.waitVisible("#files-new-dialog");
    await fill("#files-new-name", "new.txt"); await page.click('#files-new-form button[type="submit"]'); await page.waitVisible("#files-editor");
    await fill("#files-editor textarea", "new file\n"); await page.click("#files-save"); await status("succeeded"); await idle();
    await page.click("#files-editor-close"); await page.waitVisible('[data-path="new-dir/new.txt"]');
    const before = fileWrites().length;
    await page.click(rowAction("new-dir/new.txt", "delete")); await close(false); await idle(); assert.equal(fileWrites().length, before);
    await page.click(rowAction("new-dir/new.txt", "delete")); await page.waitVisible("#confirm-dialog"); await page.key("Escape"); await idle();
    assert.equal(fileWrites().length, before);
    await page.click(rowAction("new-dir/new.txt", "delete")); await close(true); await idle();
    assert.equal(state.files.has("new-dir/new.txt"), false);
    assert.ok(fileWrites().every((call) => !call.body.path.startsWith("/") && !call.body.path.includes(":")));
  });

  await test("chunked binary upload, drag-and-drop multi-file upload, >32MiB guard, abort cleanup, and cancelable download", async () => {
    await reset();
    // 1) >1MiB binary round-trip upload + download with SHA-256 parity across multiple 512KiB chunks.
    const payloadSize = 1150000; // >1MiB -> 3 chunks of 512KiB
    const binaryPayload = Buffer.alloc(payloadSize);
    for (let i = 0; i < payloadSize; i += 1) binaryPayload[i] = (i * 31 + (i >> 8)) & 0xff;
    binaryPayload[0] = 0x00; binaryPayload[1] = 0xff;
    const expectedHash = sha256(binaryPayload);
    const binPath = join(outputDir, "blob-roundtrip.bin");
    await writeFile(binPath, binaryPayload);
    await page.click("#files-upload");
    await attach(binPath);
    await status("succeeded"); await idle();
    const chunkCalls = state.calls.filter((call) => call.action === "files" && call.body.action === "upload-chunk");
    const commitCall = state.calls.find((call) => call.action === "files" && call.body.action === "upload-commit" && call.body.path === "blob-roundtrip.bin");
    assert.ok(chunkCalls.length >= 3, `expected >=3 chunks for 1.15MB file, got ${chunkCalls.length}`);
    assert.ok(commitCall, "upload-commit called");
    assert.equal(commitCall.body.sha256, expectedHash, "commit sends exact SHA-256");
    assert.equal(sha256(state.files.get("blob-roundtrip.bin")), expectedHash, "stored binary bytes match SHA-256");
    await page.waitVisible('[data-path="blob-roundtrip.bin"]');
    await page.click(rowAction("blob-roundtrip.bin", "download"));
    await eventually(async () => {
      try {
        const downloaded = await readFile(join(downloads, "blob-roundtrip.bin"));
        return downloaded.length === payloadSize && sha256(downloaded) === expectedHash;
      } catch { return false; }
    }, "chunked binary download matches exact SHA-256", 20000);

    // 2) Drag-and-drop multi-file upload onto #files-browser.
    await page.evaluate(`(() => {
      const browser = document.querySelector('#files-browser');
      const dt = new DataTransfer();
      dt.items.add(new File(["drag-one\\n"], "drag-a.txt", { type: "text/plain" }));
      dt.items.add(new File([new Uint8Array([0, 1, 2, 255])], "drag-b.bin", { type: "application/octet-stream" }));
      browser.dispatchEvent(new DragEvent('dragenter', { bubbles: true, cancelable: true, dataTransfer: dt }));
      browser.dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: dt }));
    })()`);
    await eventually(() => state.files.has("drag-a.txt") && state.files.has("drag-b.bin"), "drag-and-drop multi-file uploaded");
    assert.equal(Buffer.from(state.files.get("drag-a.txt")).toString("utf8"), "drag-one\n");
    assert.equal(Buffer.from(state.files.get("drag-b.bin")).equals(Buffer.from([0, 1, 2, 255])), true);

    // 3) >32MiB file is rejected client-side without issuing upload-init.
    const initsBefore = state.calls.filter((c) => c.body.action === "upload-init").length;
    await page.evaluate(`(() => {
      const browser = document.querySelector('#files-browser');
      const fakeBig = new File(["x"], "huge.bin", { type: "application/octet-stream" });
      Object.defineProperty(fakeBig, "size", { value: 33 * 1024 * 1024 });
      const dt = { types: ["Files"], files: [fakeBig] };
      const ev = new Event("drop", { bubbles: true, cancelable: true });
      Object.defineProperty(ev, "dataTransfer", { value: dt });
      browser.dispatchEvent(ev);
    })()`);
    await eventually(() => text("#files-transfers").then((t) => /32MiB/.test(t)), ">32MiB rejection shown in transfer bar");
    assert.equal(state.calls.filter((c) => c.body.action === "upload-init").length, initsBefore, ">32MiB file never calls upload-init");

    // 4) Chunk failure triggers upload-abort cleanup.
    state.uploadChunkError = true;
    const abortFile = join(outputDir, "abort-me.bin");
    await writeFile(abortFile, Buffer.from([1, 2, 3, 4]));
    await page.click("#files-upload");
    await attach(abortFile);
    await eventually(() => state.abortedUploads.length > 0, "failed chunk upload triggers upload-abort cleanup");
    assert.equal(state.uploads.size, 0, "aborted upload session cleaned up");
    state.uploadChunkError = false;

    // 5) Cancelable download mid-transfer.
    let releaseDownload;
    state.downloadGate = { seen: false, promise: new Promise((resolve) => { releaseDownload = resolve; }) };
    try {
      await page.click(rowAction("blob-roundtrip.bin", "download"));
      await eventually(() => state.downloadGate.seen, "download stream held");
      await page.waitVisible("#files-transfers .files-transfer button");
      await page.click("#files-transfers .files-transfer button");
      await eventually(() => page.evaluate(`document.querySelector('#app-status').dataset.state === 'cancelled'`), "download cancelled cleanly");
    } finally {
      state.downloadGate = null;
      releaseDownload();
    }
  });

  await test("file read/write/list failures remain distinct and preserve drafts", async () => {
    await reset();
    await page.click("#files-new-text"); await page.waitVisible("#files-new-dialog");
    await fill("#files-new-name", "../../escape.txt"); await page.click('#files-new-form button[type="submit"]');
    assert.match(await text('#files-new-dialog [data-dialog-feedback]'), /相对路径/);
    await page.click('#files-new-dialog [data-dialog-close]');
    state.readError = true; await page.click(file("root.txt")); await status("failed");
    await eventually(() => text("#files-status").then((message) => message.includes("读取文件失败")), "file read failure received");
    assert.match(await text("#files-status"), /读取文件失败/);
    state.readError = false; await page.click(file("root.txt")); await page.waitVisible("#files-editor");
    await fill("#files-editor textarea", "retain on failed write\n"); state.writeError = true;
    await page.click("#files-save"); await status("failed"); await idle();
    assert.equal(await value("#files-editor textarea"), "retain on failed write\n");
    await page.click("#files-editor-close"); await close(true);
    state.listError = true; await page.click("#files-refresh"); await status("failed");
    await eventually(() => page.evaluate(`document.querySelector('#files-list').dataset.stale === 'true'`), "directory marked as stale");
    assert.equal(await page.evaluate(`document.querySelector('#files-list').dataset.stale`), "true");
    assert.ok(await page.visible('[data-path="root.txt"]'), "failed list preserves labelled old data");
  });

  await test("long file paths and text scroll within their own regions", async () => {
    const long = "directory-".repeat(12);
    await reset("files", "alpha", () => { state.files.set(long, null); state.files.set(`${long}/long.txt`, "long-token-".repeat(1000)); });
    await page.click(file(long)); await page.waitVisible(`[data-path="${long}/long.txt"]`);
    for (const width of [1440, 375]) {
      await capture("files", width);
      assert.ok(await page.evaluate(`document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1`));
    }
    await page.click(file(`${long}/long.txt`)); await page.waitVisible("#files-editor");
    assert.ok(await page.evaluate(`document.querySelector('#files-editor textarea').scrollWidth > document.querySelector('#files-editor textarea').clientWidth`));
    assert.ok(await page.evaluate(`document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1`));
  });

  await test("failed listing for a new owner cannot reuse or operate old file rows", async () => {
    for (const [agent, id] of [["node-b", "bravo"], ["node-a", "no-ports"]]) {
      await reset();
      await page.evaluate(`window.oldFileRow = document.querySelector('[data-path="root.txt"] .files-name')`);
      state.listErrorOwner = `${agent}/${id}`;
      if (agent === "node-b") { await page.selectAgent(agent); await page.waitVisible('[data-id="bravo"]'); }
      else { await page.click("#detail-back"); await page.waitVisible('[data-id="no-ports"]'); }
      await page.click(`[data-id="${id}"] [data-action="detail"]`); await page.waitVisible("#app-detail");
      await page.click('#detail-nav [data-section="files"]');
      await eventually(() => page.evaluate(`document.querySelector('#files-status').dataset.state === 'failed'`), "new owner listing failed");
      assert.equal(await page.evaluate(`document.querySelectorAll('#files-list li').length`), 0, `${agent}/${id} must not show alpha files`);
      await page.evaluate(`window.oldFileRow.click()`);
      assert.equal(await page.visible("#files-editor"), false, "detached old row cannot open editor in new owner");
      assert.equal(fileWrites().length, 0);
      const expected = agent === "node-b" ? "bravo original\n" : "other application original\n";
      assert.equal(state.filesByOwner.get(`${agent}/${id}`).get("root.txt"), expected);
      state.listErrorOwner = ""; await page.click("#files-refresh"); await page.waitVisible('[data-path="root.txt"]');
      await page.click(file("root.txt")); await page.waitVisible("#files-editor");
      assert.equal(await value("#files-editor textarea"), expected, "same-name file comes from the selected owner");
      assert.equal(fileWrites().length, 0);
    }
  });

  await test("same-owner directory snapshots and stale row callbacks retain their path identity", async () => {
    await reset("files", "alpha", () => state.files.set("docs/root.txt", "nested original\n"));
    await page.evaluate(`window.oldFileRow = document.querySelector('[data-path="root.txt"] .files-name')`);
    state.listError = true; await page.click(file("docs"));
    await eventually(() => page.evaluate(`document.querySelector('#files-list').dataset.stale === 'true'`), "same-owner failed navigation keeps a labelled snapshot");
    assert.ok(await page.visible('[data-path="root.txt"]'));
    assert.equal(await text("#files-breadcrumb"), "工作区");
    state.listError = false; await page.click(file("docs")); await page.waitVisible('[data-path="docs/root.txt"]');
    await page.evaluate(`window.oldFileRow.click()`);
    assert.equal(await page.visible("#files-editor"), false, "old root row cannot open a file in the newer directory snapshot");
    await page.click(file("docs/root.txt")); await page.waitVisible("#files-editor");
    assert.equal(await value("#files-editor textarea"), "nested original\n");
    assert.equal(await text("#files-editor-name"), "docs/root.txt");
    await page.click('#detail-nav [data-section="overview"]');
    await page.evaluate(`window.oldFileRow.click()`);
    assert.equal(fileWrites().length, 0);
  });

  await test("mkdir success remains explicit when its directory refresh fails", async () => {
    await reset(); state.listErrorAfterMkdir = true;
    await page.click("#files-mkdir"); await page.waitVisible("#files-mkdir-dialog");
    await fill("#files-mkdir-name", "created-before-refresh-failure"); await page.click('#files-mkdir-form button[type="submit"]');
    await idle();
    assert.equal(state.files.has("created-before-refresh-failure"), true);
    assert.equal(await page.evaluate(`document.querySelector('#app-status').dataset.state`), "partial");
    assert.match(await text("#app-status"), /已创建.*刷新失败/);
    assert.equal(fileWrites().filter((call) => call.body.action === "mkdir").length, 1);
    state.listError = false; await page.click("#files-refresh"); await page.waitVisible('[data-path="created-before-refresh-failure"]');
    assert.equal(fileWrites().filter((call) => call.body.action === "mkdir").length, 1);
  });

  await test("file dialogs and pending choosers keep their directory target", async () => {
    await reset();
    const pending = hold("/api/apps/alpha/files");
    await page.click(file("docs")); await eventually(() => pending.seen, "directory navigation held");
    await page.click("#files-mkdir"); await page.waitVisible("#files-mkdir-dialog");
    await fill("#files-mkdir-name", "pinned-parent");
    pending.release(); await delay(150);
    await page.click('#files-mkdir-form button[type="submit"]'); await idle();
    assert.equal(state.files.has("pinned-parent"), true);
    assert.equal(state.files.has("docs/pinned-parent"), false);
  });

  await test("a file chooser from an old node cannot upload into the new context", async () => {
    await reset();
    const path = join(outputDir, "node-bound-upload.txt"); await writeFile(path, "fixture content\n");
    const before = fileWrites().length;
    await page.click("#files-upload");
    await page.selectAgent("node-b"); await page.waitVisible('[data-id="bravo"]');
    await attach(path); await delay(150);
    assert.equal(fileWrites().length, before);
    assert.equal(await value("#agent-select"), "node-b");
  });

  await test("logs render ANSI colors and resets as safe text", async () => {
    await reset("logs", "alpha", () => {
      state.logs.web = "\x1b[1;34mblue\ncontinued\x1b[0m plain\n\x1b[38;5;196mindexed\x1b[0m \x1b[38;2;12;34;56mrgb\x1b[0m\n\x1b]8;;https://example.test\x07<script>unsafe</script>\x1b]8;;\x07\x1b[2K done\n";
    });
    await eventually(() => text("#logs-view").then((value) => value.includes("unsafe")), "ANSI snapshot");
    const actual = await page.evaluate(`(() => {
      const root = document.querySelector('#logs-view');
      const spans = [...root.querySelectorAll('.log-line > span')];
      const find = (text) => spans.find((span) => span.textContent === text);
      return {text:root.textContent, blue:getComputedStyle(find('blue')).color,
        continued:getComputedStyle(find('continued')).color, bold:getComputedStyle(find('blue')).fontWeight,
        plain:find(' plain').style.color, indexed:getComputedStyle(find('indexed')).color,
        rgb:getComputedStyle(find('rgb')).color, markup:root.querySelectorAll('script,a').length};
    })()`);
    assert.equal(actual.blue,"rgb(96, 165, 250)");
    assert.equal(actual.continued,actual.blue);
    assert.equal(actual.bold,"700");
    assert.equal(actual.plain,"");
    assert.equal(actual.indexed,"rgb(255, 0, 0)");
    assert.equal(actual.rgb,"rgb(12, 34, 56)");
    assert.equal(actual.markup,0);
    assert.match(actual.text,/<script>unsafe<\/script>/);
    assert.doesNotMatch(actual.text,/\x1b/);
    await capture("logs-ansi",1440); await capture("logs-ansi",375);
  });

  await test("logs distinguish empty, failure and retained snapshots and reject old services", async () => {
    await reset("logs"); await eventually(() => text("#logs-view").then((value) => value.includes("web ready")),"initial web snapshot");
    const previous = await text("#logs-view");
    state.logsError = true; await page.click("#logs-refresh"); await eventually(() => page.evaluate(`document.querySelector('#logs-status').dataset.error === 'true'`),"failed snapshot");
    assert.equal(await text("#logs-view"),previous);
    assert.match(await text("#logs-status"),/保留上次快照.*最近读取.*\d{2}:\d{2}/);
    state.logsError = false;
    const old = hold("/api/apps/alpha/logs"); await page.click("#logs-refresh"); await eventually(() => old.seen,"held old web snapshot"); old.detach();
    await choose("#logs-service","worker"); await eventually(() => text("#logs-view").then((value) => value.includes("worker ready")),"new worker snapshot");
    old.release(); await delay(150); assert.match(await text("#logs-view"),/worker ready/); assert.doesNotMatch(await text("#logs-view"),/web ready/);
    state.logs.worker = ""; await page.click("#logs-refresh"); await page.waitVisible("#logs-empty");
    assert.equal(await text("#logs-view"),"");
    await page.click("#logs-pause");
    await choose("#logs-service", "web");
    await eventually(() => text("#logs-view").then((value) => value.includes("web ready")), "service refreshes once even while paused");
    assert.equal(await page.evaluate(`document.querySelector("#logs-pause").getAttribute("aria-pressed")`), "true");
    await page.click("#logs-pause");
    await choose("#logs-service", "worker");
    await page.waitVisible("#logs-empty");
    state.logs.worker = "worker ready\n"; await page.click("#logs-refresh"); await eventually(() => text("#logs-view").then((value) => value.includes("worker ready")),"snapshot restored");
    await capture("logs",1440); await capture("logs",375);
    await reset("logs","alpha",() => {state.logsError = true;});
    await eventually(() => text("#logs-status").then((message) => message.includes("日志读取失败")),"initial log read failure");
    assert.equal(await text("#logs-view"),"");
    assert.equal(await page.visible("#logs-empty"),false,"first-read failure is not an empty successful snapshot");
    await reset("logs","no-ports");
    assert.match(await text("#logs-status"),/没有可查看的服务/);
    assert.equal(state.logsCalls.length,0);
  });

  await test("logs poll every four seconds and pause/leave invalidate in-flight reads", async () => {
    await reset("logs"); await eventually(() => state.logsCalls.length >= 1,"first snapshot read");
    const first = state.logsCalls.at(-1).at;
    await eventually(() => state.logsCalls.length >= 2,"four-second poll",7000);
    assert.ok(state.logsCalls.at(-1).at - first >= 3500,"poll is a four-second snapshot interval");
    const previous = await text("#logs-view");
    const held = hold("/api/apps/alpha/logs"); state.logs.web = "must-not-overwrite-paused\n";
    await page.click("#logs-refresh"); await eventually(() => held.seen,"held snapshot before pause");
    await page.click("#logs-pause"); held.release(); await delay(150);
    assert.equal(await text("#logs-view"),previous);
    const pausedCount = state.logsCalls.length; await delay(4300); assert.equal(state.logsCalls.length,pausedCount);
    await page.click("#logs-refresh"); await eventually(() => state.logsCalls.length === pausedCount + 1,"manual snapshot while paused");
    assert.equal(await page.evaluate(`document.querySelector('#logs-pause').getAttribute('aria-pressed')`),"true");
    await page.click("#logs-pause"); await eventually(() => text("#logs-view").then((value) => value.includes("must-not-overwrite-paused")),"resume snapshot");
    await page.click('#detail-nav [data-section="overview"]');
    const leftCount = state.logsCalls.length; await delay(4300); assert.equal(state.logsCalls.length,leftCount);
  });

  await test("hidden browser document suspends polling and resumes when visible", async () => {
    await reset("logs"); await eventually(() => state.logsCalls.length > 0,"initial snapshot");
    const {targetInfo} = await page.send("Target.getTargetInfo",{});
    const other = await page.send("Target.createTarget",{url:"about:blank"});
    await page.send("Target.activateTarget",{targetId:other.targetId});
    await eventually(() => page.evaluate(`document.visibilityState === 'hidden'`),"browser tab becomes hidden");
    const hiddenCount = state.logsCalls.length; await delay(4300); assert.equal(state.logsCalls.length,hiddenCount);
    await page.send("Target.closeTarget",{targetId:other.targetId}); await page.send("Target.activateTarget",{targetId:targetInfo.targetId});
    await eventually(() => state.logsCalls.length > hiddenCount,"visible tab resumes snapshot");
  });

  await test("log snapshots copy, download and follow the newest line", async () => {
    await reset("logs", "alpha", () => {
      state.logs.web = Array.from({ length: 120 }, (_, index) => `line ${index} ready`).join("\n") + "\n";
    });
    await eventually(() => text("#logs-view").then((value) => value.includes("line 119 ready")), "long snapshot");
    const following = () => page.evaluate(`document.querySelector('#logs-follow').getAttribute('aria-pressed')`);
    assert.equal(await following(), "true", "following starts on");
    await page.evaluate(`(() => {
      const shell = document.querySelector('.logs-terminal-shell');
      const gesture = () => { shell.dispatchEvent(new WheelEvent('wheel', { bubbles: true, deltaY: -120 })); shell.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })); };
      gesture();
      shell.scrollTop = 0;
      shell.dispatchEvent(new Event('scroll', { bubbles: false }));
    })()`);
    await eventually(async () => (await following()) === "false", "scrolling up pauses following");
    await page.click("#logs-follow");
    await eventually(async () => (await following()) === "true", "the toggle resumes following");
    await page.evaluate(`Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async(t)=>{window.__copiedLog=t;}}})`);
    await page.click("#logs-copy");
    await eventually(() => page.evaluate(`(window.__copiedLog||'').includes('line 119 ready')`), "copied snapshot");
    assert.equal(await page.evaluate(`(window.__copiedLog||'').includes('line 0 ready')`), true, "copy keeps the whole snapshot");
    const copied = await page.evaluate(`window.__copiedLog||''`);
    assert.equal(copied.split("\n").filter(Boolean).length, 120, "copy keeps one line per painted row");
    assert.ok(copied.includes("line 0 ready\nline 1 ready"), "copy keeps the line breaks the reader sees");
    const before = await readdir(downloads);
    await page.click("#logs-download");
    await eventually(async () => (await readdir(downloads)).length > before.length, "downloaded log file");
    const added = (await readdir(downloads)).filter((name) => !before.includes(name));
    const content = await readFile(join(downloads, added[0]), "utf8");
    assert.match(content, /line 119 ready/, "download matches the visible snapshot");
    assert.equal(content.split("\n").filter(Boolean).length, 120, "download keeps one line per painted row");
    assert.ok(content.includes("line 0 ready\nline 1 ready"), "download keeps the line breaks the reader sees");
    // Timestamps stay attached to their own line in copy and download.
    const stamped = "2026-05-01T10:00:00Z ready\n2026-05-01T10:00:01Z second line";
    state.logs.web = `${stamped}\n`;
    await page.click("#logs-refresh");
    await eventually(() => page.evaluate(`document.querySelector('#logs-view').textContent.includes('second line')`), "timestamped snapshot");
    await page.click("#logs-copy");
    await eventually(() => page.evaluate(`window.__copiedLog === ${JSON.stringify(stamped)}`), "copy keeps the timestamped snapshot verbatim");
    // The download may land under the same name or a numbered one, so the
    // snapshot is matched by content: the file must hold exactly the text the
    // reader sees, line breaks and timestamps included.
    await page.click("#logs-download");
    await eventually(async () => {
      for (const name of await readdir(downloads)) {
        if (name.endsWith(".crdownload")) continue;
        try { if ((await readFile(join(downloads, name), "utf8")) === stamped) return true; } catch { /* still being written */ }
      }
      return false;
    }, "download keeps the timestamped snapshot verbatim", 20000);
    await page.click("#logs-pause");
  });

  await test("all-services merged logs render colored service badges and single-service apps stay concise", async () => {
    await reset("logs", "alpha", () => {
      state.logs.web = "2026-12-07T10:00:00Z ready\n2026-12-07T10:00:01Z WARN slow upstream\n";
      state.logs.worker = "2026-12-07T10:00:02Z ERROR job failed\n";
    });
    const options = await page.evaluate(`Array.from(document.querySelectorAll('#logs-service option')).map((o) => ({v:o.value,t:o.textContent}))`);
    assert.deepEqual(options[0], { v: "__all__", t: "全部服务" }, "multi-service app offers 全部服务 at top");
    await choose("#logs-service", "__all__");
    await eventually(() => page.evaluate(`document.querySelectorAll('#logs-view .log-service-badge').length === 3`), "merged logs render service badges");
    assert.ok(state.logsCalls.some((c) => c.service === "__all__"), "all-services request sends service=__all__");
    const badges = await page.evaluate(`Array.from(document.querySelectorAll('#logs-view .log-service-badge')).map((b) => ({text:b.textContent, tone:b.dataset.tone}))`);
    assert.deepEqual(badges.map((b) => b.text), ["web", "web", "worker"]);
    assert.ok(badges.every((b) => b.tone !== ""), "service badges receive visual tone indices");
    await capture("logs-all-services", 1440);
    await page.click("#logs-pause");

    // Single-service app does not add __all__.
    await page.selectAgent("node-b");
    await page.waitVisible('[data-id="bravo"]');
    await page.click('[data-id="bravo"] [data-action="detail"]');
    await page.waitVisible("#app-detail");
    await page.click('#detail-nav [data-section="logs"]');
    await page.waitVisible("#logs-service");
    const singleOpts = await page.evaluate(`Array.from(document.querySelectorAll('#logs-service option')).map((o) => o.value)`);
    assert.deepEqual(singleOpts, ["web"], "single-service app keeps selector concise");
  });

  await test("logs diagnostics support search/regex, level filter, wrap, fullscreen Escape, truncation banner and filtered/full copy", async () => {
    await reset("logs", "alpha", () => {
      state.logs.web = [
        "2026-12-07T10:00:00Z INFO server ready",
        "2026-12-07T10:00:01Z WARN cache miss alpha-key",
        "2026-12-07T10:00:02Z ERROR database timeout alpha-key",
        "2026-12-07T10:00:03Z INFO request finished",
      ].join("\n") + "\n";
      state.logsTruncated = true;
    });
    await eventually(() => text("#logs-view").then((v) => v.includes("request finished")), "diagnostics log snapshot loaded");
    // Truncation banner is displayed when backend sets logs_truncated=true.
    assert.equal(await page.visible("#logs-truncated-banner"), true, "truncation banner shown");
    assert.match(await text("#logs-truncated-banner"), /尾部片段/);

    // Level segmented filter shows accurate counts and filters rows.
    const counts = await page.evaluate(`({
      all: document.querySelector('[data-logs-level-count="all"]').textContent,
      error: document.querySelector('[data-logs-level-count="error"]').textContent,
      warn: document.querySelector('[data-logs-level-count="warn"]').textContent,
    })`);
    assert.deepEqual(counts, { all: "4", error: "1", warn: "1" });
    await page.click('#logs-level-filter [data-logs-level="error"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view .log-line').length`), 1);
    assert.match(await text("#logs-view"), /database timeout/);
    await page.click('#logs-level-filter [data-logs-level="warn"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view .log-line').length`), 1);
    assert.match(await text("#logs-view"), /cache miss/);
    await page.click('#logs-level-filter [data-logs-level="all"]');
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view .log-line').length`), 4);

    // Keyword search highlights matches, jumps prev/next, and supports matches-only + filtered vs full copy.
    await fill("#logs-search", "alpha-key");
    await eventually(() => page.visible("#logs-match-count"), "match count shown");
    assert.equal(await text("#logs-match-count"), "命中 1 / 2");
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view mark.log-hit').length`), 2);
    await page.click("#logs-match-next");
    assert.equal(await text("#logs-match-count"), "命中 2 / 2");
    await page.click("#logs-match-prev");
    assert.equal(await text("#logs-match-count"), "命中 1 / 2");

    await page.click("#logs-matches-only");
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view .log-line').length`), 2);
    assert.equal(await page.visible("#logs-filter-banner"), true);
    assert.equal(await text("#logs-copy"), "复制筛选");
    assert.equal(await page.visible("#logs-copy-full"), true);
    assert.equal(await page.visible("#logs-download-full"), true);

    await page.evaluate(`Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText:async(t)=>{window.__copiedLog=t;}}})`);
    await page.click("#logs-copy");
    await eventually(() => page.evaluate(`(window.__copiedLog||'').split('\\n').length === 2`), "filtered copy copies 2 matching lines");
    await page.click("#logs-copy-full");
    await eventually(() => page.evaluate(`(window.__copiedLog||'').split('\\n').length === 4`), "full copy copies all 4 snapshot lines");

    // Regex mode handles invalid regex gracefully without crashing, and supports valid regex.
    await page.click("#logs-regex");
    await page.click("#logs-options-toggle");
    await fill("#logs-exclude", "[invalid");
    await page.click("#logs-options-toggle");
    assert.match(await text("#logs-regex-error"), /排除/);
    await page.click("#logs-options-toggle");
    await page.evaluate("(() => {const input = document.querySelector('#logs-exclude'); input.value = ''; input.dispatchEvent(new Event('input'));})()");
    await page.click("#logs-options-toggle");
    await fill("#logs-search", "[invalid");
    assert.equal(await page.visible("#logs-regex-error"), true, "invalid regex shows inline alert");
    assert.equal(await page.evaluate(`document.querySelector('#logs-search').getAttribute('aria-invalid')`), "true");
    await fill("#logs-search", "ERROR|WARN");
    assert.equal(await page.visible("#logs-regex-error"), false);
    assert.equal(await page.evaluate(`document.querySelectorAll('#logs-view .log-line').length`), 2);

    // Wrap toggle & fullscreen expand (Escape exits fullscreen only without leaving detail).
    await page.click("#logs-wrap");
    assert.equal(await page.evaluate(`document.querySelector('#logs-view').classList.contains('logs-terminal--nowrap')`), true);
    await page.click("#logs-fullscreen");
    assert.equal(await page.evaluate(`document.querySelector('#logs-panel').classList.contains('is-fullscreen')`), true);
    await page.key("Escape");
    await eventually(() => page.evaluate(`!document.querySelector('#logs-panel').classList.contains('is-fullscreen')`), "Escape exits fullscreen logs");
    assert.equal(await page.visible("#app-detail"), true, "Escape from fullscreen keeps detail open");

    // Auto-refresh preserves search query, regex mode, level filter and wrap state.
    const callsBefore = state.logsCalls.length;
    await eventually(() => state.logsCalls.length > callsBefore, "auto-refresh ticked with filters active", 7000);
    assert.equal(await value("#logs-search"), "ERROR|WARN");
    assert.equal(await page.evaluate(`document.querySelector('#logs-regex').getAttribute('aria-pressed')`), "true");
    assert.equal(await page.evaluate(`document.querySelector('#logs-view').classList.contains('logs-terminal--nowrap')`), true);
    await page.click("#logs-pause");
  });

  await test("HTTP entries identify domains, ports, enabled state and actual visit URLs", async () => {
    await reset("http");
    const main = '[data-rule-ref="web-entry"]';
    const api = '[data-rule-ref="api-entry"]';
    assert.match(await text(main),/8080.*访问目标：http:\/\/web.example.test\/media/);
    assert.equal(await page.evaluate(`document.querySelector('${main} a').href`),"http://web.example.test/media");
    assert.match(await text(api),/9090/);
    assert.equal(await page.evaluate(`document.querySelector('${api} a').href`),"https://api.example.test/");
    assert.match(await text('[data-rule-ref="disabled-entry"]'),/已停用/);
    assert.equal(await page.visible('[data-rule-ref="disabled-entry"] a'),false);
    await capture("http-entries",1440); await capture("http-entries",375);
    await reset("http","no-ports");
    assert.ok(await page.visible(".http-empty")); assert.ok(await page.visible(".http-no-ports"));
    assert.equal(await page.visible(".http-form"),false);
  });

  await test("HTTP read failure is independent and retry preserves usable application data", async () => {
    await reset("http","alpha",() => {state.rulesError = true;});
    assert.match(await text("#http-feedback"),/读取失败/);
    assert.equal(await page.visible(".http-empty"),false,"read failure must not claim an empty rule list");
    assert.ok(await page.visible("#detail-title"));
    await fill('.http-form input[name="domain"]',"draft.example.test");
    state.rulesError = false; await page.click('[data-action="refresh-http"]'); await page.waitVisible('[data-rule-ref="web-entry"]');
    assert.equal(await value('.http-form input[name="domain"]'),"draft.example.test");
    assert.equal(await page.visible("#http-feedback"),false);
  });

  await test("HTTP create/delete cancel, failure and successful refresh follow the host result", async () => {
    await reset("http");
    await choose('.http-form select[name="port"]',"9090"); await fill('.http-form input[name="domain"]',"new.example.test");
    await page.click('.http-form button[type="submit"]'); await close(false); await idle(); assert.equal(ruleWrites().length,0);
    state.rulesWriteError = true; await page.click('.http-form button[type="submit"]'); await close(true); await status("failed"); await idle();
    assert.equal(await value('.http-form input[name="domain"]'),"new.example.test"); assert.equal(state.apps[0].rules.length,3);
    state.rulesWriteError = false; await page.click('.http-form button[type="submit"]'); await close(true); await status("succeeded"); await idle();
    assert.deepEqual(ruleWrites().at(-1).body,{domain:"new.example.test",port:9090});
    await page.waitVisible('[data-rule-ref="created-entry"]');
    const remove = '[data-rule-ref="created-entry"] [data-action="delete-http"]';
    const before = ruleWrites().length;
    await page.click(remove); await close(false); await idle(); assert.equal(ruleWrites().length,before);
    state.rulesWriteError = true; await page.click(remove); await close(true); await status("failed"); await idle();
    assert.ok(await page.visible('[data-rule-ref="created-entry"]'));
    state.rulesWriteError = false; await page.click(remove); await close(true); await status("succeeded"); await idle();
    assert.equal(await page.visible('[data-rule-ref="created-entry"]'),false);
    state.rulesErrorAfterWrite = true;
    await fill('.http-form input[name="domain"]',"partial.example.test"); await page.click('.http-form button[type="submit"]'); await close(true); await status("partial"); await idle();
    assert.match(await text("#app-status"),/已创建.*刷新失败/);
    assert.ok(state.apps[0].rules.some((rule) => rule.domain === "partial.example.test"));
  });

  await test("upgraded logs send tail/since/timestamps/color options, escape safely, and handle legacy fallback", async () => {
    await reset("logs", "alpha", () => {
      state.logs.web = "\x1b[32m<script>alert(1)</script> ok\x1b[0m\n";
    });
    await eventually(() => state.logsCalls.length >= 1, "initial logs loaded");
    await page.click("#logs-options-toggle");
    await choose("#logs-tail", "500");
    await choose("#logs-since", "1h");
    await page.click("#logs-timestamps");
    await page.click("#logs-color");
    await eventually(() => state.logsCalls.some((c) => c.tail === 500 && c.since === "1h" && c.timestamps === true && c.color === true), "upgraded log options sent");
    // Wait for the response to render in #logs-view before checking escaping and timestamps.
    await eventually(() => page.evaluate(`(document.querySelector('#logs-view')?.textContent || '').includes('<script>alert(1)</script>') && (Boolean(document.querySelector('#logs-view .log-time')) || (document.querySelector('#logs-view')?.textContent || '').includes('2026-12-07T10:00:00Z'))`), "upgraded logs rendered");
    // Verify HTML/script content in ANSI logs is escaped as safe text (zero <script> elements).
    const safeCheck = await page.evaluate(`({
      scripts: document.querySelectorAll('#logs-view script').length,
      text: document.querySelector('#logs-view')?.textContent || '',
      hasTimestamp: Boolean(document.querySelector('#logs-view .log-time')) || (document.querySelector('#logs-view')?.textContent || '').includes('2026-12-07T10:00:00Z'),
    })`);
    assert.equal(safeCheck.scripts, 0, "no script element injected from ANSI log");
    assert.match(safeCheck.text, /<script>alert\(1\)<\/script>/);
    assert.equal(safeCheck.hasTimestamp, true, "timestamps rendered");

    // Legacy Agent fallback displays banner cleanly.
    await page.click("#logs-options-toggle");
    assert.match(await text("#logs-options-summary"), /500.*1 小时.*时间戳.*ANSI/);
    state.logsLegacyFallback = true;
    await page.click("#logs-refresh");
    await page.waitVisible("#logs-legacy-banner");
    state.logsLegacyFallback = false;
    await page.click("#logs-pause");
  });

  await test("disk-only fallback keeps the overview, distinguishes missing capabilities and recovers on refresh", async () => {
    v050.reset();
    const snapshot = v050.nodeResourcesByAgent["node-a"];
    const images = snapshot.images;
    Object.assign(snapshot, { images: [], unsupported_reason: "details_unavailable" });
    v050.resourcesDetailsSupported = false;
    await navigate("?agent_id=node-a&section=resources&tab=images");
    await page.waitVisible("#resources-legacy-banner");
    await page.waitVisible("#resources-disk-metrics .ui-metric");
    assert.match(await text("#resources-legacy-banner"), /刷新重试/);
    assert.doesNotMatch(await text("#resources-panel-images"), /暂无镜像数据/);
    assert.equal(await page.visible("#resources-search"), false);
    await page.click("#res-tab-unmanaged");
    await page.waitVisible("#resources-panel-unmanaged .unmanaged-card");
    assert.equal(await page.visible("#resources-legacy-banner"), false);
    await page.click("#res-tab-images");
    snapshot.unsupported_reason = "legacy_agent_proxy";
    await page.click("#workspace-refresh");
    await eventually(async () => (await text("#resources-legacy-banner")).includes("检查 Agent"), "legacy notice");
    v050.resourcesDetailsSupported = true;
    snapshot.images = images;
    delete snapshot.unsupported_reason;
    await page.click("#workspace-refresh");
    await page.waitVisible("#resources-panel-images tbody tr");
    assert.equal(await page.visible("#resources-legacy-banner"), false);
    assert.equal(await page.visible("#resources-search"), true);
  });

  await test("Nodes & Resources tabs manage images/volumes/networks and unmanaged import-draft + controlled stop", async () => {
    v050.reset();
    await navigate("?agent_id=node-a");
    await page.waitVisible("#nav-tab-resources");
    await page.click("#nav-tab-resources");
    await page.waitVisible("#resources-disk-metrics .ui-metric");
    assert.equal(await page.evaluate(`document.querySelectorAll('#resources-disk-metrics .ui-metric').length`), 4);
    await page.waitVisible("#resources-panel-images .resources-table tbody tr");

    // In-use image remove button is disabled; unused image can be removed safely with confirm.
    const imgStates = await page.evaluate(`Array.from(document.querySelectorAll('#resources-panel-images tbody tr')).map((r) => ({
      name: r.children[1]?.textContent?.trim() || '',
      disabled: Boolean(r.querySelector('button')?.disabled),
    }))`);
    assert.equal(imgStates.find((i) => i.name.includes("nginx:1.27"))?.disabled, true, "in-use image remove is disabled");
    assert.equal(imgStates.find((i) => i.name.includes("alpine:3.19"))?.disabled, false, "unused image remove is enabled");

    const rowsBefore = imgStates.length;
    await page.evaluate(`Array.from(document.querySelectorAll('#resources-panel-images tbody tr')).find((r) => r.children[1].textContent.includes('alpine:3.19')).querySelector('button').click()`);
    await close(true);
    await eventually(() => v050.calls.some((c) => c.action === "image-remove" && c.body.image === "alpine:3.19"), "POST /api/nodes/images/remove called");
    await eventually(() => page.evaluate(`document.querySelectorAll('#resources-panel-images tbody tr').length === ${rowsBefore - 1}`), "removed image disappeared from table");

    // Volumes and Networks tabs render read-only tables.
    await page.click("#res-tab-volumes");
    await page.waitVisible("#resources-panel-volumes .resources-table tbody tr");
    assert.match(await text("#resources-panel-volumes"), /alpha_pgdata/);
    await page.click("#res-tab-networks");
    await page.waitVisible("#resources-panel-networks .resources-table tbody tr");
    assert.match(await text("#resources-panel-networks"), /alpha_default/);

    // Unmanaged tab discovers groups, generates stripped import draft into Deploy drawer, and supports controlled stop.
    await page.click("#res-tab-unmanaged");
    await page.waitVisible("#resources-panel-unmanaged .unmanaged-card");
    assert.match(await text("#resources-panel-unmanaged"), /legacy-blog.*standalone-redis/);
    await page.click('[data-unmanaged-import="compose:legacy-blog"]');
    await page.waitVisible("#create-form");
    await page.waitVisible("#create-unmanaged-banner");
    assert.equal(await value('#create-form input[name="id"]'), "legacy-blog");
    assert.match(await value('#create-form textarea[name="compose"]'), /ghost:5-alpine/);
    assert.equal(await value('#create-form textarea[name="env"]'), "DB_PASSWORD=\n");
    await page.click("#create-unmanaged-stop");
    await close(true);
    await eventually(() => v050.calls.some((c) => c.action === "unmanaged-stop" && c.body.confirm === true), "POST /api/nodes/unmanaged/stop called with confirm");
    await page.waitVisible("#create-unmanaged-stop-status");
    assert.match(await text("#create-unmanaged-stop-status"), /原容器已停止/);
    await page.click("#create-cancel");
    await close(true);
  });

  await test("batch unused dangling image removal shows immediate progress, locks controls, avoids <none> refs, and clears selection", async () => {
    v050.reset();
    const resSnap = v050.nodeResourcesByAgent["node-a"];
    resSnap.images = [
      {
        id: "sha256:aaaa000000001111",
        repository: "nginx",
        tag: "1.27",
        ref: "nginx:1.27",
        size: "187MB",
        size_bytes: 187 * 1024 * 1024,
        created_since: "2 weeks ago",
        in_use: true,
        dangling: false,
      },
      ...Array.from({ length: 12 }, (_, idx) => ({
        id: `873ec3df3b${String(idx).padStart(2, "0")}`,
        repository: "eceasy/cli-proxy-api",
        tag: "<none>",
        ref: idx === 0 ? "eceasy/cli-proxy-api:<none>" : `873ec3df3b${String(idx).padStart(2, "0")}`,
        size: "299MB",
        size_bytes: 299 * 1024 * 1024,
        created_since: "5 weeks ago",
        in_use: false,
        dangling: true,
      })),
    ];
    await navigate("?agent_id=node-a");
    await page.waitVisible("#nav-tab-resources");
    await page.click("#nav-tab-resources");
    await page.waitVisible("#resources-panel-images .resources-table tbody tr");
    await choose("#resources-image-filter", "unused");
    await eventually(() => page.evaluate(`document.querySelectorAll('#resources-panel-images tbody tr').length === 12`), "12 unused dangling rows visible");
    await page.click('#resources-panel-images thead input[type="checkbox"]');
    await page.waitVisible("#resources-remove-selected");
    assert.match(await text("#resources-remove-selected"), /移除选中未使用镜像 \(12\)/);

    const heldRemove = hold("/api/nodes/images/remove");
    await page.click("#resources-remove-selected");
    await close(true);
    await eventually(() => heldRemove.seen, "first batch image remove request in flight");
    const midFlight = await page.evaluate(`({
      btnDisabled: Boolean(document.querySelector('#resources-remove-selected')?.disabled),
      btnText: document.querySelector('#resources-remove-selected')?.textContent || '',
      loadingVisible: !document.querySelector('#resources-loading')?.hidden,
      loadingText: document.querySelector('#resources-loading')?.textContent || '',
      statusVisible: !document.querySelector('#app-status')?.hidden,
      statusText: document.querySelector('#app-status')?.textContent || '',
      allRowBtnsDisabled: Array.from(document.querySelectorAll('#resources-panel-images tbody button')).every((b) => b.disabled),
      allRowCbsDisabled: Array.from(document.querySelectorAll('#resources-panel-images tbody input[type="checkbox"]')).every((c) => c.disabled),
    })`);
    assert.equal(midFlight.btnDisabled, true, "batch remove button disables immediately while removing");
    assert.match(midFlight.btnText, /正在移除 \d+\/12…/, `button shows live progress: ${midFlight.btnText}`);
    assert.equal(midFlight.loadingVisible, true, "inline loading status shows progress");
    assert.match(midFlight.loadingText, /正在安全移除未使用镜像 \(\d+\/12\)…/);
    assert.equal(midFlight.statusVisible, true, "toast status shows live removal progress");
    assert.equal(midFlight.allRowBtnsDisabled, true, "row remove buttons lock during batch removal");
    assert.equal(midFlight.allRowCbsDisabled, true, "row checkboxes lock during batch removal");

    heldRemove.release();
    await eventually(() => page.evaluate(`document.querySelector('#resources-remove-selected')?.hidden === true`), "batch remove button hides after all removed");
    await eventually(() => page.evaluate(`document.querySelectorAll('#resources-panel-images tbody tr').length === 0`), "all 12 unused images removed");
    const removedImages = v050.calls.filter((c) => c.action === "image-remove").map((c) => c.body.image);
    assert.equal(removedImages.length, 12, "all 12 images requested for removal");
    assert.equal(removedImages.some((r) => r.includes("<none>")), false, "never sends <none> image ref to backend");

    // Partial failure persists #resources-error after refresh and re-enables row controls.
    resSnap.images = [
      { id: "sha256:bad111111111", repository: "nginx", tag: "1.27", ref: "nginx:1.27", size: "187MB", size_bytes: 187 * 1024 * 1024, created_since: "2 weeks ago", in_use: false, dangling: false },
    ];
    v050.imageRemoveInUse = true;
    await page.click("#workspace-refresh");
    await eventually(() => page.evaluate(`document.querySelectorAll('#resources-panel-images tbody tr').length === 1`), "reloaded single unused row");
    await page.click('#resources-panel-images tbody button');
    await close(true);
    await eventually(() => page.evaluate(`!document.querySelector('#resources-error')?.hidden && document.querySelector('#resources-error')?.textContent.includes('失败 1')`), "partial/failed removal persists #resources-error after refresh");
    assert.equal(await page.evaluate(`Boolean(document.querySelector('#resources-panel-images tbody button')?.disabled)`), false, "row remove button re-enabled after failed removal");
    v050.imageRemoveInUse = false;
  });

  await test("weak-network logs enforce single-flight non-overlapping polling and failure backoff", async () => {
    await reset("logs", "alpha");
    await eventually(() => state.logsCalls.length >= 1, "initial logs snapshot");
    const held = hold("/api/apps/alpha/logs");
    const countBefore = state.logsCalls.length;
    await page.click("#logs-refresh");
    await eventually(() => held.seen, "in-flight logs request held");
    // Wait >4.5s while first request is still in-flight; single-flight must not stack a second request.
    await delay(4500);
    assert.equal(state.logsCalls.length, countBefore, "no overlapping log poll while request is in flight");
    held.release();
    await eventually(() => state.logsCalls.length === countBefore + 1, "held request completes cleanly");

    // Consecutive failure backs off beyond 4s (8s on first failure).
    state.logsError = true;
    const failStart = state.logsCalls.length;
    await page.click("#logs-refresh");
    await eventually(() => state.logsCalls.length === failStart + 1, "failing refresh recorded");
    await delay(4500);
    assert.equal(state.logsCalls.length, failStart + 1, "backoff prevents 4s retry storm after failure");
    state.logsError = false;
    await page.click("#logs-pause");
  });

  await test("R2 Dozzle logs: safe pure-DOM JSON expand & field filter, exclude, ±2 context, --until fallback, prefs persistence, and Quick Logs drawer", async () => {
    const sampleLogs = [
      '2026-12-20T01:00:00Z {"level":"info","module":"health","msg":"heartbeat ping"}',
      '2026-12-20T01:00:01Z plain context before error',
      '\x1b[36mweb-1 |\x1b[0m 2026-12-20T01:00:02Z {"level":"error","module":"auth","msg":"token failed <img src=x onerror=window.__xss=1>","status":401}',
      '2026-12-20T01:00:03Z plain context after error',
      '2026-12-20T01:00:04Z distant trailing line',
    ].join("\n") + "\n";
    try {
      await page.evaluate(`localStorage.removeItem('nre.docker-app.log_prefs')`);
      await reset("logs", "alpha", () => {
        state.logs.web = sampleLogs;
      });
      await choose("#logs-service", "web");
      await eventually(() => page.evaluate(`document.querySelector('#logs-view').textContent.includes('heartbeat ping')`), "sample logs loaded");

      // Enable JSON formatting + ANSI color together: ANSI-prefixed JSON lines still render as structured DOM, zero XSS
      await page.click("#logs-options-toggle");
      await page.click("#logs-color");
      await page.click("#logs-json");
      assert.equal(await page.evaluate(`document.querySelector('#logs-color')?.getAttribute('aria-pressed')`), "true", "ANSI color enabled");
      await eventually(() => page.evaluate(`document.querySelectorAll('#logs-view .log-line--json').length === 2`), "JSON lines (including ANSI-prefixed) rendered as structured DOM");
      assert.equal(await page.evaluate(`Boolean(window.__xss) || document.querySelectorAll('#logs-view img, #logs-view script').length > 0`), false, "zero XSS injection in JSON logs");

      await page.click('#logs-view .log-line--json .log-json-toggle');
      await eventually(() => page.evaluate(`!document.querySelector('#logs-view .log-json-detail')?.hidden`), "JSON detail expands on click");

      // Click module=auth pill to populate search filter and match structured JSON line
      await page.click('[data-log-json-filter="module=auth"]');
      assert.equal(await value("#logs-search"), "module=auth");

      // Matches-only + ±2 context lines shows hit + surrounding context lines
      await page.click("#logs-matches-only");
      await choose("#logs-context-lines", "2");
      await eventually(() => page.evaluate(`document.querySelectorAll('#logs-view .log-line--context').length >= 2`), "±2 context lines displayed around match");

      // Exclude filter hides heartbeat ping lines
      await page.evaluate(`(() => {
        const s = document.querySelector('#logs-search'); s.value = ''; s.dispatchEvent(new Event('input', {bubbles:true}));
        const e = document.querySelector('#logs-exclude'); e.value = 'heartbeat'; e.dispatchEvent(new Event('input', {bubbles:true}));
      })()`);
      await page.click("#logs-matches-only"); // turn off matches-only
      await eventually(() => page.evaluate(`!document.querySelector('#logs-view').textContent.includes('heartbeat ping')`), "exclude filter hides heartbeat line");

      // --until sends until param and legacy fallback disables control + shows banner
      state.logsUntilUnsupported = true;
      await choose("#logs-until", "15m");
      await eventually(() => state.logsCalls.some((c) => c.until === "15m"), "until param sent to backend");
      await eventually(() => page.evaluate(`document.querySelector('#logs-until')?.disabled === true && !document.querySelector('#logs-until-banner')?.hidden`), "legacy Agent fallback disables --until and shows notice");
      state.logsUntilUnsupported = false;

      // Refresh interval + log prefs persist across reload
      await choose("#logs-refresh-interval", "10000");
      await choose("#logs-tail", "500");
      await navigate("?agent_id=node-a&app=alpha&section=logs");
      await page.waitVisible("#logs-view");
      assert.equal(await value("#logs-refresh-interval"), "10000", "refresh interval persisted");
      assert.equal(await value("#logs-tail"), "500", "tail persisted");
      assert.equal(await page.evaluate(`document.querySelector('#logs-json')?.getAttribute('aria-pressed')`), "true", "JSON toggle persisted");

      // Quick Logs drawer from app card without leaving list view, and stops polling on close
      await navigate("?agent_id=node-a");
      await page.waitVisible('.app-card[data-id="alpha"] [data-action="quick-logs"]');
      await eventually(() => page.evaluate(`!(document.querySelector('#workspace-sync-meta')?.textContent || '').includes('刷新中')`), "workspace sync settled");
      const logsBefore = state.logsCalls.length;
      await page.click('.app-card[data-id="alpha"] [data-action="quick-logs"]');
      await page.waitVisible("#quick-logs-dialog");
      await eventually(() => state.logsCalls.length > logsBefore, "quick logs drawer fetched logs");
      await eventually(() => page.evaluate(`document.querySelector('#quick-logs-view').textContent.includes('plain context')`), "quick logs rendered");
      await page.click("#quick-logs-close");
      await eventually(() => page.evaluate(`!document.querySelector('#quick-logs-dialog')?.open`), "quick logs drawer closed");
      const countAtClose = state.logsCalls.length;
      await delay(1200);
      assert.equal(state.logsCalls.length, countAtClose, "closing quick logs drawer stops further requests");
    } finally {
      state.logsUntilUnsupported = false;
      await page.evaluate(`localStorage.removeItem('nre.docker-app.log_prefs')`);
    }
  });

  await test("R3/R4/R7: anomaly badges & overview diagnostics (zero N+1), Quick Config, Revisions Diff/Rollback, Resources app links/sort/inspect, and topology + list_prefs persistence", async () => {
    state.reset();
    const origAlpha = state.apps.find((a) => a.id === "alpha");
    try {
      // Set anomaly badges on alpha and verify list load triggers ZERO /diagnostics calls
      if (origAlpha) {
        origAlpha.status = "异常";
        origAlpha.anomaly_badges = ["oom", "unhealthy"];
      }
      v050.diagnosticsByApp = {
        alpha: {
          app_id: "alpha",
          agent_id: "node-a",
          healthy: false,
          observed_at: "2026-12-20T01:00:00Z",
          findings: [{
            code: "oom_killed",
            severity: "critical",
            service: "web",
            title: "容器因内存超限被系统终止（OOMKilled）",
            reason: "服务 web 触发宿主机 OOM Killer（Exit 137），建议提高内存上限或排查内存泄漏。",
            evidence: ["OOMKilled = true", "ExitCode = 137"],
            log_excerpt: "fatal error: runtime: out of memory",
            actions: [{ kind: "logs", service: "web" }, { kind: "quick_config", service: "web" }, { kind: "rollback" }],
          }],
        },
      };
      const diagCountBefore = v050.calls.filter((c) => c.action === "diagnostics").length;
      await navigate("?agent_id=node-a");
      await page.waitVisible('.app-card[data-id="alpha"]');
      assert.equal(v050.calls.filter((c) => c.action === "diagnostics").length, diagCountBefore, "list load must not trigger N+1 /diagnostics");
      assert.match(await text('.app-card[data-id="alpha"]'), /OOM.*健康检查失败|健康检查失败.*OOM/, "list card shows anomaly micro-badges");

      // Open detail overview: diagnostics card renders on demand with evidence & actions
      await page.click('.app-card[data-id="alpha"] [data-action="detail"]');
      await page.waitVisible("#overview-diagnostics-card");
      assert.match(await text("#overview-diagnostics-card"), /OOMKilled/, "overview diagnostic card shows root cause");

      // Quick Config drawer handles build-only service (empty image omitted) and empty existing env var deletion (delete: true)
      v050.quickConfigServices = [
        {
          name: "builder",
          image: "",
          ports: [],
          restart: "unless-stopped",
          cpus: "",
          memory_limit: "",
          environment: [{ key: "EMPTY_VAR", value: "", sensitive: false, masked: false, has_value: false, in_env_file: false }],
        },
      ];
      await page.click('#overview-diagnostics-card [data-diag-action="quick_config"]');
      await page.waitVisible("#quick-config-dialog");
      await eventually(() => page.evaluate(`document.querySelectorAll('#quick-config-content .quick-config-service').length === 1`), "quick config service form rendered");
      await page.click('#quick-config-content [aria-label="删除环境变量 EMPTY_VAR"]');
      await page.click("#quick-config-submit");
      await eventually(() => v050.calls.some((c) => c.action === "quick-config-apply"), "quick config apply-draft submitted");
      const qcApplyCall = v050.calls.find((c) => c.action === "quick-config-apply");
      const qcSvc = qcApplyCall?.body?.services?.[0] || {};
      assert.equal(Object.prototype.hasOwnProperty.call(qcSvc, "image"), false, "build-only service omits empty image field from quick-config patch");
      assert.equal(qcSvc.environment?.some((e) => e.key === "EMPTY_VAR" && e.delete === true), true, "deleting existing empty env var sends delete:true");
      await page.waitVisible("#compose-diff-dialog");
      await page.click("#compose-diff-cancel");
      await eventually(() => page.evaluate(`!document.querySelector('#compose-diff-dialog')?.open`), "diff dialog closed");
      v050.quickConfigServices = null;

      // Overview "配置体检" button opens Compose tab & triggers preflight lint + engine check, and submit blocks on engine check failure
      state.previewLintFindings = [
        { code: "missing_restart", severity: "warning", service: "web", message: "建议配置 restart: unless-stopped", fixable: true, fix_action: "add_restart_policy" },
      ];
      state.previewEngineCheck = { supported: true, valid: false, message: "services.web.ports invalid" };
      await page.click('#detail-overview [data-action="compose-lint"]');
      await page.waitVisible("#compose-preflight .lint-panel");
      assert.match(await text("#compose-preflight"), /services\.web\.ports invalid/, "Compose tab preflight renders engine check error on open");
      await page.click('#compose-form button[type="submit"]');
      await eventually(() => page.evaluate(`document.querySelector('#compose-form .form-feedback')?.textContent?.includes('services.web.ports invalid')`), "submit blocks and reports compose engine check failure");
      assert.ok(await page.visible("#compose-preflight .lint-panel"), "lint findings preserved after blocked submit");
      state.previewLintFindings = [];
      state.previewEngineCheck = null;
      await page.click('#detail-nav [data-section="overview"]');
      await page.waitVisible("#overview-diagnostics-card");

      // Version History drawer opens, diffs any two versions (v1 -> v2), and closes cleanly
      await page.click('#overview-diagnostics-card [data-diag-action="rollback"]');
      await page.waitVisible("#revisions-dialog");
      await eventually(() => page.evaluate(`document.querySelectorAll('#revisions-list .revision-row').length === 2`), "revisions list rendered");
      await choose("#revisions-base", "rev-1");
      await choose("#revisions-target", "rev-2");
      assert.match(await text("#revisions-diff"), /nginx:1\.28/, "any-two-version revision diff rendered");
      await page.click("#revisions-close");
      await eventually(() => page.evaluate(`!document.querySelector('#revisions-dialog')?.open`), "revisions drawer closed");

      // R7: VIEW_MODE_KEY topology + nre.docker-app.list_prefs persist across reload
      await navigate("?agent_id=node-a");
      await page.waitVisible("#view-mode-switch");
      await page.click('#view-mode-switch [data-view-mode="topology"]');
      await choose("#app-sort", "mem");
      await navigate("?agent_id=node-a");
      await page.waitVisible("#app-topology-wrap");
      assert.equal(await page.evaluate(`document.querySelector('#view-mode-switch [data-view-mode="topology"]')?.getAttribute('aria-pressed')`), "true", "topology view mode persisted across reload");
      assert.equal(await value("#app-sort"), "mem", "sort preference persisted across reload");

      // R7: Resources table sort, Volume/Network inspect drawer + legacy fallback, and linked app jump
      v050.reset();
      const resSnap = v050.nodeResourcesByAgent["node-a"];
      if (resSnap?.images?.[0]) resSnap.images[0].managed_apps = ["alpha"];
      await page.click("#nav-tab-resources");
      await page.waitVisible("#resources-panel-images .resources-sort-btn");
      await page.click('#resources-panel-images .resources-sort-btn[data-sort-col="size"]');
      assert.equal(await page.evaluate(`document.querySelector('#resources-panel-images th[aria-sort="descending"]')?.textContent.includes('大小')`), true, "images table sorts by size");

      await page.click("#res-tab-volumes");
      await page.waitVisible('#resources-panel-volumes [data-resource-inspect="volume"]');
      await page.click('#resources-panel-volumes [data-resource-inspect="volume"]');
      await page.waitVisible("#resource-inspect-dialog");
      await eventually(() => page.evaluate(`document.querySelector('#resource-inspect-body').textContent.includes('/var/lib/docker/volumes/')`), "volume read-only inspect drawer renders mountpoint");
      await page.click("#resource-inspect-close");
      await eventually(() => page.evaluate(`!document.querySelector('#resource-inspect-dialog')?.open`), "resource inspect closed");

      // Legacy Agent fallback in Volume inspect drawer
      v050.resourceInspectUnsupported = true;
      await page.click('#resources-panel-volumes [data-resource-inspect="volume"]');
      await page.waitVisible("#resource-inspect-dialog");
      await eventually(() => page.evaluate(`document.querySelector('#resource-inspect-body').textContent.includes('请升级 Agent')`), "legacy Agent volume inspect shows upgrade notice");
      await page.click("#resource-inspect-close");
      v050.resourceInspectUnsupported = false;

      // Clickable linked app jumps directly to app detail
      await page.click('#resources-panel-volumes [data-open-app="alpha"]');
      await page.waitVisible("#app-detail");
      assert.match(await text("#detail-title"), /alpha/, "clicking linked app in resources opens app detail");

      // R7: Deploy drawer expanded templates (30+), category counts, deployed badge, preview, and URL import
      await navigate("?agent_id=node-a");
      await page.waitVisible("#deploy-toggle");
      await page.click("#deploy-toggle");
      await page.waitVisible("#create-form");
      const tplCount = await page.evaluate(`window.DockerAppCatalog.TEMPLATES.length`);
      assert.ok(tplCount >= 35, `expanded template catalog has 35+ templates (got ${tplCount})`);
      const nestedInteractive = await page.evaluate(`document.querySelectorAll('#create-template-list button button, #create-template-list button [role="button"]').length`);
      assert.equal(nestedInteractive, 0, "template cards must not nest interactive controls inside buttons");
      assert.equal(await page.evaluate(`document.querySelector('[data-template-preview="site"]')?.tagName`), "BUTTON", "template preview control is a native sibling button");
      await page.click("#create-templates-toggle");
      await page.click('[data-template-preview="site"]');
      await page.waitVisible("#create-template-preview");
      assert.match(await text("#create-template-preview"), /:8080/, "template preview shows default port");

      // Remote URL import SSRF rejection preserves draft, valid HTTPS fills draft
      await page.click("#url-import-summary");
      await fill("#url-import-input", "http://127.0.0.1/compose.yml");
      await page.click("#url-import-btn");
      await page.waitVisible("#url-import-error");
      assert.match(await text("#url-import-error"), /安全策略拒绝/, "SSRF URL rejected");

      await fill("#url-import-input", "https://github.com/acme/demo/blob/main/docker-compose.yml");
      await page.click("#url-import-btn");
      await eventually(() => value('#create-form textarea[name="compose"]').then((v) => v.includes("8099:80")), "valid HTTPS URL populates compose draft");
      await page.click("#create-back");
      await close(true); // discard dirty draft
    } finally {
      state.reset();
      state.previewLintFindings = [];
      state.previewEngineCheck = null;
      v050.diagnosticsByApp = {};
      v050.quickConfigServices = null;
      v050.resourceInspectUnsupported = false;
      await page.evaluate(`localStorage.removeItem('nre.docker-app.view_mode'); localStorage.removeItem('nre.docker-app.list_prefs');`);
    }
  });

  await test("keyboard returns to the selected route when two domains share a port", async () => {
    state.reset();
    await navigate("?agent_id=node-a");
    await page.waitVisible("#app-list .app-card");
    await page.click('#view-mode-switch [data-view-mode="topology"]');
    const route = '[data-topology-app="alpha"][data-topology-action="manage"]';
    await page.waitVisible(route);
    const second = route + '[data-topology-key="disabled-entry"]';
    await page.evaluate(`document.querySelector('${second}').focus()`);
    assert.ok(await page.evaluate(`document.activeElement.matches('${second}')`));
    await page.key(" ");
    await page.waitVisible("#detail-http");
    await page.evaluate("document.querySelector('#detail-back').focus()");
    await page.key(" ");
    await eventually(() => page.evaluate(`document.activeElement.matches('${second}')`), "focus returns to the second route on port 9090");
    await page.click('#view-mode-switch [data-view-mode="cards"]');
  });
}
