package shadowsocksserver

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestControllerServesPanelAssetsFromManifestTree(t *testing.T) {
	var _ http.Handler = (*Controller)(nil)
	controller := &Controller{}
	bodies := map[string]string{}
	for _, route := range []string{"/", "/app.js", "/style.css", "/ui-kit.css", "/ui-kit.js"} {
		recorder := httptest.NewRecorder()
		controller.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, route, nil))
		if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 {
			t.Fatalf("embedded route %q failed: status=%d", route, recorder.Code)
		}
		policy := recorder.Header().Get("Content-Security-Policy")
		for _, directive := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'"} {
			if !strings.Contains(policy, directive) {
				t.Fatalf("embedded route %q lacks CSP %q: %q", route, directive, policy)
			}
		}
		body := recorder.Body.String()
		if strings.Contains(body, "http://") || strings.Contains(body, "https://") {
			t.Fatalf("embedded asset %q contains an external absolute dependency", route)
		}
		bodies[route] = body
	}
	page := bodies["/"]
	script := bodies["/app.js"]
	style := bodies["/style.css"]
	kitCSS := bodies["/ui-kit.css"]
	kitJS := bodies["/ui-kit.js"]

	// The page runs the shared kit in host mode: the kit owns theme resolution,
	// so the page must not carry its own copy of the theme mapping.
	for _, required := range []string{
		`data-theme-mode="host"`,
		`src="ui-kit.js"`,
		`href="ui-kit.css"`,
		`class="ui-page`,
		`class="ui-page-head`,
		`data-ui-tabs`,
		`class="ui-tabs"`,
		`data-agent-picker="workspace"`,
		`id="agent-select"`,
		`id="share-host"`,
		`id="share-host-save"`,
		`id="share-host-auto"`,
		`id="create-toggle"`,
		`id="empty-create"`,
		`id="workspace-metrics"`,
		`id="app-loading"`,
		`id="app-unavailable"`,
		`id="app-denied"`,
		`id="app-status"`,
		`id="app-context"`,
		`id="app-undeployed"`,
		`id="app-node-empty"`,
		`id="app-offline"`,
		`id="app-execution-unavailable"`,
		`id="app-workspace"`,
		`id="tab-btn-listens"`,
		`id="tab-btn-routing"`,
		`id="listen-list"`,
		`id="listen-loading"`,
		`id="listen-error"`,
		`id="listen-retry"`,
		`id="app-empty"`,
		`id="listen-detail"`,
		`id="detail-title"`,
		`id="detail-meta"`,
		`id="detail-batch"`,
		`id="detail-select-all"`,
		`id="detail-batch-enable"`,
		`id="detail-batch-disable"`,
		`id="detail-batch-delete"`,
		`id="detail-users"`,
		`id="detail-actions"`,
		`id="create-dialog"`,
		`id="create-form"`,
		`id="create-error"`,
		`id="append-error"`,
		`id="upstream-error"`,
		`id="route-error"`,
		`id="detail-status"`,
		`id="append-submit"`,
		`id="upstream-submit"`,
		`id="route-submit"`,
		`id="advanced-keys"`,
		`id="server-psk-field"`,
		`id="append-dialog"`,
		`id="upstream-dialog"`,
		`id="route-dialog"`,
		`id="confirm-dialog"`,
		`id="qr-dialog"`,
		`id="routing-panel"`,
		`id="route-default-action"`,
		`id="route-save-default"`,
		`id="routing-error"`,
		`id="routing-retry"`,
		`id="route-rules"`,
		`id="route-rules-table"`,
		`id="route-rules-empty"`,
		`id="route-upstreams"`,
		`id="route-upstreams-table"`,
		`id="route-upstreams-empty"`,
		`id="open-route-dialog"`,
		`id="open-upstream-dialog"`,
		`id="open-remote-source-dialog"`,
		`id="remote-source-dialog"`,
		`id="listen-edit-form"`,
		`id="listen-edit-error"`,
		`id="route-reorder-bar"`,
		`id="upstream-test-draft"`,
		`id="upstream-probe-agent"`,
		`id="qr-uri-preview"`,
		`id="qr-download"`,
		`class="ui-dialog`,
		`ui-dialog--drawer`,
		`ui-metric-grid`,
		`ui-segmented`,
		`ui-input-group`,
		`data-ui-password-toggle`,
		`class="ui-table`,
		`ui-empty`,
		`ui-error-state`,
		`ui-loading`,
		`ui-skeleton`,
		`ui-badge`,
		`name="method"`,
		`name="port"`,
		`name="password"`,
		`name="server_psk"`,
	} {
		if !strings.Contains(page, required) {
			t.Fatalf("panel page missing %q", required)
		}
	}
	if strings.Count(page, "data-ui-dialog") < 8 {
		t.Fatal("short-task dialogs must all opt into the kit dialog behaviour")
	}
	for _, required := range []string{
		"Shadowsocks 服务",
		"选择节点",
		"新增监听",
		"追加用户",
		"连接地址",
		"恢复自动",
		"复制 ss://",
		"二维码",
		"数据集分流",
		"分流规则",
		"上游节点",
		"默认动作",
		"请先到插件详情页部署执行面",
		"再回到本页新增或改动监听",
		"该节点暂时无法执行监听",
		"还不能执行 Shadowsocks",
		"shadowsocks-server 插件状态",
	} {
		if !strings.Contains(page, required) && !strings.Contains(script, required) {
			t.Fatalf("panel missing %q", required)
		}
	}
	if strings.Contains(page, "ui.schema") || strings.Contains(page, "plugin=") || strings.Contains(page, "订阅") || strings.Contains(page, "ss2022://") {
		t.Fatal("panel page must not require config UI, SIP003, subscription, or ss2022://")
	}
	for _, fragment := range []string{"配额", "过期", "扫码", "SIP003", "ss2022://", "api/accounts", "api/server-psk/rotate"} {
		if strings.Contains(page, fragment) || strings.Contains(script, fragment) {
			t.Fatalf("panel still exposes excluded entry %q", fragment)
		}
	}

	// The primary CTA leads in the page header; node scope controls precede the listen list.
	headerEnd := strings.Index(page, "</header>")
	listIndex := strings.Index(page, `id="listen-list"`)
	createIndex := strings.Index(page, `id="create-toggle"`)
	if createIndex < 0 || headerEnd < 0 || createIndex > headerEnd || listIndex < 0 || headerEnd > listIndex {
		t.Fatal("first screen must lead with #create-toggle in the header before the listen list")
	}
	for _, control := range []string{`id="agent-select"`, `id="listen-filter"`, `id="share-host"`} {
		index := strings.Index(page, control)
		if index < 0 || index > listIndex {
			t.Fatalf("node toolbar must render %s before the listen list", control)
		}
	}
	mainEnd := strings.Index(page, "</main>")
	dialogIndex := strings.Index(page, `id="create-dialog"`)
	if mainEnd < 0 || dialogIndex < mainEnd {
		t.Fatal("the create dialog must live outside the first-screen flow")
	}

	for _, required := range []string{
		"/panel-api/agents",
		"/panel-api/plugins/shadowsocks-server",
		"api/listens",
		"api/execution",
		"api/share-host",
		"share_host_source",
		"mountAgentSearchSelect",
		"复制 ss://",
		"host_port",
		"二维码",
		"append-form",
		"已复制",
		"暂时无法执行",
		"请先在插件详情页部署执行面",
		"api/upstreams",
		"api/routing",
		"moveRoute",
		"removeRoute",
		"default_upstream_id",
		"secret_ref",
		"switchWorkspaceTab",
		"ROUTE_PRESETS",
		"NREUI",
		"ui-card listen-card",
		"route-row",
		"ui-table",
		"setListenLoading",
		"showListenError",
		"nameInput.focus()",
		"beforeunload",
		"draftDialogs",
		"requestCloseDraft",
		"confirmDiscardDraft",
		"aria-busy",
		"errorText",
		"网络连接失败",
		"正在保存",
		"正在追加用户",
		"正在添加上游",
		"正在添加规则",
		"停用用户",
		"停用上游节点",
		"batchMutateUsers",
		"selectedUserIDs",
		"syncBatchActions",
		"已选",
		"refreshWorkspaceInPlace",
		"renameUser",
		"/rename",
		"/update",
		"api/upstreams/test",
		"parseAnyTLSURI",
		"testDraftUpstream",
		"toggleRuleEnabled",
		"reorderRulesLocally",
		"switchRoutingTab",
		"switchDetailTab",
		"ui-switch",
	} {
		if !strings.Contains(script, required) {
			t.Fatalf("panel script missing %q", required)
		}
	}
	if strings.Contains(script, "applyHostTheme") || strings.Contains(script, `document.documentElement.setAttribute("data-theme"`) {
		t.Fatal("theme resolution must come from ui-kit.js host mode")
	}
	assertLoadAgentsKeepsDeployedInstanceTargets(t, page, script)
	assertListenCardIsSummary(t, page, script)
	assertListenDetailIsDialog(t, page, script)
	assertWriteGate(t, script)

	inactive := httptest.NewRecorder()
	controller.ServeHTTP(inactive, httptest.NewRequest(http.MethodGet, "/api/listens?agent_id=agent-1", nil))
	if inactive.Code != http.StatusServiceUnavailable || !strings.Contains(inactive.Body.String(), serviceNotReady) {
		t.Fatalf("inactive panel=%d %s", inactive.Code, inactive.Body.String())
	}

	for _, required := range []string{
		".node-toolbar",
		".workspace-metrics",
		".filter-chip",
		".listen-grid",
		".listen-card",
		".listen-binding-note",
		".drawer-segmented",
		".account-rename-form",
		".routing-grid",
		".routing-table",
		".routing-presets",
		".route-drag-handle",
		".route-reorder-bar",
		".status-line",
		".agent-search-select",
		".agent-search-select__status--offline",
		".account-ops",
		".account-batch",
		".account-select",
		".qr-image",
		".form-error",
		".detail-status",
		".agent-search-select__state",
		`#confirm-ok[data-danger="true"]`,
		"min-height: var(--ui-touch)",
		"@media (max-width: 1100px)",
		"@media (max-width: 900px)",
		"@media (max-width: 768px)",
		"@media (max-width: 640px)",
		"@media (max-width: 480px)",
		"var(--ui-",
	} {
		if !strings.Contains(style, required) {
			t.Fatalf("panel stylesheet missing %q", required)
		}
	}
	for _, legacy := range []string{"--color-", "#d94880", "#f4a0c0", "tunnel-glow", "min(52rem", "min(64rem", "min(880px)"} {
		if strings.Contains(style, legacy) {
			t.Fatalf("panel stylesheet still contains retired value %q", legacy)
		}
	}
	if strings.Contains(page, `class="backdrop"`) {
		t.Fatal("panel still includes decorative body backdrop")
	}
	if strings.Contains(style, ".setup-hero") || strings.Contains(style, "radial-gradient(42rem 26rem") {
		t.Fatal("panel stylesheet still contains the retired setup decoration")
	}

	// The committed kit copies are packaged with the plugin and expose the
	// host themes and theme-family contract the page relies on.
	for _, required := range []string{`[data-theme="fresh-green"]`, `[data-theme="sakura-night"]`, "--ui-border:", "--ui-primary:"} {
		if !strings.Contains(kitCSS, required) {
			t.Fatalf("ui-kit.css missing %q", required)
		}
	}
	for _, required := range []string{"HOST_THEMES", "applyFromStorage", "data-theme-family"} {
		if !strings.Contains(kitJS, required) {
			t.Fatalf("ui-kit.js missing %q", required)
		}
	}
	manifest, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"assets/ui/ui-kit.css", "assets/ui/ui-kit.js"} {
		if !strings.Contains(string(manifest), required) {
			t.Fatalf("plugin.yaml must package %q", required)
		}
	}
}

func TestPanelAssetsMatchManifestTree(t *testing.T) {
	for _, name := range []string{"index.html", "app.js", "style.css", "ui-kit.css", "ui-kit.js"} {
		want, err := os.ReadFile(filepath.Join("assets", "ui", name))
		if err != nil {
			t.Fatal(err)
		}
		got, err := panelUIAssets.ReadFile("assets/ui/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(want, got) {
			t.Fatalf("assets/ui/%s drifted from embedded panel asset", name)
		}
	}
}

func jsConstFunction(script, name string) string {
	sig := "const " + name + " = "
	start := strings.Index(script, sig)
	if start < 0 {
		return ""
	}
	rest := script[start:]
	arrow := strings.Index(rest, "=>")
	if arrow < 0 {
		return ""
	}
	body := rest[arrow:]
	open := strings.Index(body, "{")
	if open < 0 {
		return ""
	}
	depth := 0
	for i := open; i < len(body); i++ {
		switch body[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return rest[:arrow+i+1]
			}
		}
	}
	return ""
}

func jsContainsIdent(src, name string) bool {
	for start := 0; start <= len(src); {
		i := strings.Index(src[start:], name)
		if i < 0 {
			return false
		}
		i += start
		if (i == 0 || !jsIdentByte(src[i-1])) && (i+len(name) == len(src) || !jsIdentByte(src[i+len(name)])) {
			return true
		}
		start = i + len(name)
	}
	return false
}

func jsIdentByte(b byte) bool {
	return b == '_' || b == '$' || (b >= '0' && b <= '9') || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func assertListenCardIsSummary(t *testing.T, page, script string) {
	t.Helper()
	titleFn := jsConstFunction(script, "listenTitle")
	if titleFn == "" {
		t.Fatal("listenTitle is missing")
	}
	for _, want := range []string{"users[0]", "defaultUserName"} {
		if !strings.Contains(titleFn, want) {
			t.Fatalf("listenTitle missing %q", want)
		}
	}
	if strings.Contains(titleFn, ".sort(") || strings.Contains(titleFn, ".find(") {
		t.Fatal("listenTitle must keep users[0] as the insertion-order title source")
	}
	if strings.Contains(titleFn, "端口 ${listen.port}") {
		t.Fatal("listenTitle still uses 端口 ${listen.port} as title")
	}
	card := jsConstFunction(script, "renderListen")
	if card == "" {
		t.Fatal("renderListen is missing")
	}
	for _, want := range []string{"运行中", "未生效"} {
		if !strings.Contains(card, want) {
			t.Fatalf("listen card missing %q", want)
		}
	}
	if !jsContainsIdent(card, "listenTitle") {
		t.Fatal("renderListen does not use listenTitle")
	}
	if strings.Contains(card, "端口 ${listen.port}") {
		t.Fatal("listen card still uses 端口 ${listen.port} as title")
	}
	for _, banned := range []string{"删除监听", "追加用户"} {
		if strings.Contains(card, banned) {
			t.Fatalf("listen card still contains %q", banned)
		}
	}
	if !jsContainsIdent(`card.append(listenFooterActions(listen));`, "listenFooterActions") ||
		!jsContainsIdent(`const account = renderUser(first, { compact: true });`, "renderUser") {
		t.Fatal("compose check would not fail the baseline listen card path")
	}
	if jsContainsIdent(card, "listenFooterActions") {
		t.Fatal("listen card still composes listenFooterActions")
	}
	if jsContainsIdent(card, "renderUser") || strings.Contains(card, "compact: true") || strings.Contains(card, "compact:true") {
		t.Fatal("listen card still embeds compact renderUser")
	}
	if !strings.Contains(page, "新增监听") && !strings.Contains(script, "新增监听") {
		t.Fatal("workspace missing 新增监听 entry")
	}
	if !strings.Contains(page, `id="create-toggle"`) || !strings.Contains(page, `id="empty-create"`) {
		t.Fatal("workspace missing create entry")
	}
	detail := jsConstFunction(script, "listenFooterActions")
	if detail == "" {
		t.Fatal("listenFooterActions is missing")
	}
	if !strings.Contains(detail, "删除监听") || !strings.Contains(detail, "追加用户") {
		t.Fatal("detail path missing 删除监听 or 追加用户")
	}
}

func assertListenDetailIsDialog(t *testing.T, page, script string) {
	t.Helper()
	if strings.Contains(page, `id="detail-dialog"`) || strings.Contains(script, "detail-dialog") {
		t.Fatal("panel still uses #detail-dialog")
	}
	if !strings.Contains(page, `<dialog id="listen-detail"`) {
		t.Fatal("panel missing dialog#listen-detail")
	}
	if strings.Contains(page, `id="detail-back"`) || strings.Contains(page, "返回列表") || strings.Contains(script, "返回列表") {
		t.Fatal("panel still uses 返回列表 as in-page nav")
	}
	if jsContainsIdent(script, "syncDetailLayout") {
		t.Fatal("panel still uses syncDetailLayout")
	}
	for _, want := range []string{
		`id="detail-title"`,
		`id="detail-meta"`,
		`id="detail-users"`,
		`id="detail-actions"`,
	} {
		if !strings.Contains(page, want) && !strings.Contains(script, want) {
			t.Fatalf("listen detail missing %q", want)
		}
	}
	for _, want := range []string{
		`id="create-dialog"`,
		`id="append-dialog"`,
		`id="confirm-dialog"`,
		`id="qr-dialog"`,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("short-task dialog missing %q", want)
		}
	}
	detail := jsConstFunction(script, "renderDetail")
	if detail == "" {
		t.Fatal("renderDetail is missing")
	}
	for _, want := range []string{"运行中", "未生效", "listenShareHost", "manage: true", "showModal"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("listen detail missing %q", want)
		}
	}
	if !jsContainsIdent(detail, "listenTitle") {
		t.Fatal("renderDetail does not use listenTitle")
	}
	if strings.Contains(detail, "端口 ${listen.port}") {
		t.Fatal("listen detail still uses 端口 ${listen.port} as title")
	}
	if !jsContainsIdent(detail, "listenFooterActions") || !jsContainsIdent(detail, "renderUser") {
		t.Fatal("listen detail no longer composes user management or listenFooterActions")
	}
	userFn := jsConstFunction(script, "renderUser")
	if userFn == "" {
		t.Fatal("renderUser is missing")
	}
	if !strings.Contains(userFn, "account-ops") || !jsContainsIdent(userFn, "renderShare") || !jsContainsIdent(userFn, "userManageButtons") {
		t.Fatal("renderUser no longer groups share and manage actions")
	}
	closeFn := jsConstFunction(script, "closeDetail")
	if closeFn == "" {
		t.Fatal("closeDetail is missing")
	}
	if !strings.Contains(closeFn, ".close()") {
		t.Fatal("closeDetail does not close the dialog")
	}
	refresh := jsConstFunction(script, "refreshOpenDetail")
	if refresh == "" {
		t.Fatal("refreshOpenDetail is missing")
	}
	if strings.Contains(refresh, "listensCache.length") {
		t.Fatal("refreshOpenDetail still keeps detail open by selecting another listen")
	}
	if !jsContainsIdent(refresh, "closeDetail") {
		t.Fatal("refreshOpenDetail does not close detail when the listen is gone")
	}
}

func assertWriteGate(t *testing.T, script string) {
	t.Helper()
	mutate := jsConstFunction(script, "canMutate")
	if mutate == "" {
		t.Fatal("canMutate is missing")
	}
	for _, want := range []string{"selectedAgentID", "agentOnline", "executionReady !== true"} {
		if !strings.Contains(mutate, want) {
			t.Fatalf("canMutate missing %q", want)
		}
	}
	sync := jsConstFunction(script, "syncSelectionActions")
	if sync == "" {
		t.Fatal("syncSelectionActions is missing")
	}
	if !strings.Contains(sync, "executionReady !== true") {
		t.Fatal("syncSelectionActions does not disable create/share-host when execution.ready is not true")
	}
	if !strings.Contains(sync, "createToggle") || !strings.Contains(sync, "shareHostSave") || !strings.Contains(sync, "shareHostInput") {
		t.Fatal("syncSelectionActions no longer disables create or share-host controls")
	}
	if !strings.Contains(script, "execution?.ready === true") {
		t.Fatal("workspace no longer records execution.ready")
	}
}

func assertLoadAgentsKeepsDeployedInstanceTargets(t *testing.T, page, script string) {
	t.Helper()
	start := strings.Index(script, "const loadAgents = async () => {")
	end := strings.Index(script, "agentPicker.onChange")
	if start < 0 || end <= start {
		t.Fatal("loadAgents is missing")
	}
	load := script[start:end]
	for _, want := range []string{
		"/panel-api/agents",
		"/panel-api/plugins/shadowsocks-server",
		"plugin.instances",
		"instance.targets",
		`agent.is_local !== true`,
		`agent.mode !== "local"`,
		"agentsCache = remotes.filter((agent) => deployed.has(agent.id))",
	} {
		if !strings.Contains(load, want) {
			t.Fatalf("loadAgents missing %q", want)
		}
	}
	if strings.Contains(load, "configure") {
		t.Fatal("loadAgents still configures shadowsocks-server onto agents")
	}
	if strings.Contains(load, "? remotes") || strings.Contains(load, ": remotes") || strings.Contains(load, "|| remotes") {
		t.Fatal("loadAgents treats all remotes as operable when the deployed list is empty")
	}
	if !strings.Contains(script, `clearWorkspace(agentsCache.length ? "empty" : "undeployed")`) {
		t.Fatal("empty deployed list does not lock the picker and workspace")
	}
	if !strings.Contains(page, `id="app-undeployed"`) || !strings.Contains(page, "请先到插件详情页部署执行面") || !strings.Contains(page, "再回到本页新增或改动监听") {
		t.Fatal("empty copy does not tell the operator to deploy the execution face on the plugin detail page first")
	}
	if !strings.Contains(script, "请先在插件详情页部署执行面") {
		t.Fatal("empty picker copy does not point at the plugin detail page")
	}
}

func cssRule(css, selector string) string {
	needle := selector + " {"
	start := strings.Index(css, needle)
	if start < 0 {
		return ""
	}
	rest := css[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

func TestPanelDialogsGuardDirtyStateAndReportErrors(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join("assets", "ui", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	style, err := os.ReadFile(filepath.Join("assets", "ui", "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	markup := string(page)
	source := string(script)

	for _, id := range []string{"create-error", "append-error", "upstream-error", "route-error"} {
		want := fmt.Sprintf(`id=%q class="form-error" role="alert" hidden`, id)
		if !strings.Contains(markup, want) {
			t.Fatalf("dialog %s must expose an in-dialog role=alert error region", id)
		}
	}
	for _, id := range []string{"create-submit", "append-submit", "upstream-submit", "route-submit"} {
		if !strings.Contains(markup, fmt.Sprintf(`id=%q`, id)) {
			t.Fatalf("dialog submit control %s is missing", id)
		}
	}
	for _, id := range []string{"detail-status"} {
		if !strings.Contains(markup, fmt.Sprintf(`id=%q`, id)) {
			t.Fatalf("detail feedback region %s is missing", id)
		}
	}

	for _, want := range []string{
		`window.addEventListener("beforeunload"`,
		"confirmDiscardDraft",
		"requestCloseDraft",
		"trackDraft",
		`dialog.addEventListener("cancel"`,
		"isDialogDirty",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("unsaved-change guard missing %q", want)
		}
	}
	if got := strings.Count(source, "if (busy) return;"); got < 6 {
		t.Fatalf("write handlers only guard %d busy paths; expected route, upstream, default, append, create, and mutation guards", got)
	}
	for _, want := range []string{`setAttribute("aria-busy", "true")`, "正在保存", "正在追加用户", "正在添加上游", "正在添加规则"} {
		if !strings.Contains(source, want) {
			t.Fatalf("busy submit feedback missing %q", want)
		}
	}
	for _, want := range []string{"该节点已使用此端口或端口不可用", "markFieldError", "showModalError", "showDetailStatus", "showFeedback"} {
		if !strings.Contains(source, want) {
			t.Fatalf("in-dialog error handling missing %q", want)
		}
	}
	for _, want := range []string{`title: "停用用户"`, `title: "停用上游节点"`, `title: "更改监听端口"`, "删除后不能恢复"} {
		if !strings.Contains(source, want) {
			t.Fatalf("destructive confirmation copy missing %q", want)
		}
	}
	for _, want := range []string{"网络连接失败", "无权执行该操作", "目标不存在", "请稍后重试", "const errorText = (error"} {
		if !strings.Contains(source, want) {
			t.Fatalf("Chinese error mapping missing %q", want)
		}
	}

	statusLabels := jsConstFunction(source, "agentStatusLabel")
	if !strings.Contains(statusLabels, `online: "在线"`) || !strings.Contains(statusLabels, `offline: "离线"`) {
		t.Fatal("agent picker must expose textual online/offline labels instead of color alone")
	}
	for _, want := range []string{"statusText", "[agentStatusLabel(status), timeAgo(agent.last_seen_at)]"} {
		if !strings.Contains(source, want) {
			t.Fatalf("agent picker does not render textual state via %q", want)
		}
	}

	touch := cssMediaBlock(string(style), "@media (max-width: 480px)")
	if touch == "" {
		t.Fatal("stylesheet is missing the 480px touch-target block")
	}
	for _, want := range []string{
		".workspace-metrics .ui-metric",
		".filter-chip",
		".agent-search-select__trigger",
		".agent-search-select__search-input",
		".agent-search-select__chip",
		".agent-search-select__option",
		"min-height: var(--ui-touch)",
	} {
		if !strings.Contains(touch, want) {
			t.Fatalf("480px touch rules missing %q", want)
		}
	}
	confirm := cssRule(string(style), `#confirm-ok[data-danger="true"]`)
	if confirm == "" || !strings.Contains(confirm, "var(--ui-danger-button") {
		t.Fatal("danger confirmation button does not use the danger button colors")
	}
}

func cssMediaBlock(css, query string) string {
	start := strings.Index(css, query)
	if start < 0 {
		return ""
	}
	open := strings.Index(css[start:], "{")
	if open < 0 {
		return ""
	}
	open += start
	depth := 0
	for i := open; i < len(css); i++ {
		switch css[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[open : i+1]
			}
		}
	}
	return ""
}
