package waf_test

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestOfficialConfigUICopyIsChineseAndBindingsStayStable(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("missing caller path")
	}
	wafDir := filepath.Dir(file)
	pluginsDir := filepath.Dir(wafDir)

	rawHandleLeak := regexp.MustCompile(`\bHandle\b`)

	manifest, err := os.ReadFile(filepath.Join(wafDir, "plugin.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(manifest), "ui_schema:") {
		t.Fatal("waf plugin.yaml must not declare ui_schema as the operator path")
	}
	page, err := os.ReadFile(filepath.Join(wafDir, "assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Web 防火墙",
		"观察中",
		"拦截",
		"排除",
		"自定义规则",
		"命中与跳过事件",
		"data-ui-tabs",
		"data-ui-dialog",
		"一键场景预设",
		"命中聚合洞察",
		"频控与封禁",
		"模拟测试",
		"纯模拟测试，不会产生真实拦截事件或修改运行状态",
		"排除此路径",
		"排除规则组",
		"排除此规则",
		"入口高级覆盖",
	} {
		if !strings.Contains(string(page), want) {
			t.Fatalf("waf management page missing %q", want)
		}
	}
	for _, forbidden := range []string{"mmdb_handle", "句柄"} {
		if strings.Contains(string(page), forbidden) {
			t.Fatalf("waf management page must not expose %q", forbidden)
		}
	}
	if rawHandleLeak.Match(page) {
		t.Fatal("waf management page still exposes host Handle copy")
	}

	ipManifest, err := os.ReadFile(filepath.Join(pluginsDir, "ip-policy", "plugin.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(ipManifest), "ui_schema:") || !strings.Contains(string(ipManifest), "ui_route_id: ip-policy") {
		t.Fatal("ip-policy must use its dedicated management route")
	}
	ipPage, err := os.ReadFile(filepath.Join(pluginsDir, "ip-policy", "assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"IP 策略", "中国大陆省份白名单", "地理数据", "诊断事件"} {
		if !strings.Contains(string(ipPage), want) {
			t.Fatalf("ip-policy management page missing %q", want)
		}
	}

	rateLimitManifest, err := os.ReadFile(filepath.Join(pluginsDir, "rate-limit", "plugin.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rateLimitManifest), "ui_schema:") || !strings.Contains(string(rateLimitManifest), "ui_route_id: rate-limit") {
		t.Fatal("rate-limit must use its dedicated management route")
	}
	if _, err := os.Stat(filepath.Join(pluginsDir, "rate-limit", "ui.schema.json")); !os.IsNotExist(err) {
		t.Fatalf("rate-limit ui.schema.json should be removed for dual-face UI (stat err = %v)", err)
	}
	rateLimitPage, err := os.ReadFile(filepath.Join(pluginsDir, "rate-limit", "assets", "ui", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rateLimitPage), "速率限制") {
		t.Fatal("rate-limit management page missing 速率限制")
	}
	if rawHandleLeak.Match(rateLimitPage) || strings.Contains(string(rateLimitPage), "句柄") {
		t.Fatal("rate-limit management page still exposes host handle copy")
	}
}
