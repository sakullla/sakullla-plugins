package dockerapp_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
)

func TestRelativeWorkdirBindsDeployWithoutHostMountConfirmation(t *testing.T) {
	root := t.TempDir()
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - ./data:/data",
		"      - ./config.yml:/app/config.yml",
		"      - cache:/var/cache",
		"",
	}, "\n")

	plan, _, err := dockerapp.ParseComposeDocument(compose, "media", "generation-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Services) != 1 {
		t.Fatalf("services = %#v", plan.Services)
	}
	service := plan.Services[0]
	if len(service.HostMounts) != 0 {
		t.Fatalf("relative binds classified as host mounts: %#v", service.HostMounts)
	}
	if !stringSetEqual(service.RelativeBinds, []string{"./data:/data", "./config.yml:/app/config.yml"}) {
		t.Fatalf("relative binds = %#v", service.RelativeBinds)
	}
	if !stringSetEqual(service.Volumes, []string{"cache"}) {
		t.Fatalf("named volumes = %#v", service.Volumes)
	}
	preview, err := dockerapp.PreviewCompose(plan)
	if err != nil {
		t.Fatal(err)
	}
	if hasRiskKind(preview, dockerapp.RiskHostMount) {
		t.Fatalf("relative binds required host-mount confirmation: %#v", preview.Items)
	}

	sourcePlan, err := dockerapp.PlanFromSource(dockerapp.ManageSpec{AppID: "media", Generation: "generation-1", Source: compose})
	if err != nil {
		t.Fatal(err)
	}
	if len(sourcePlan.Services) != 1 || len(sourcePlan.Services[0].HostMounts) != 0 || hasRiskKind(mustPreview(t, sourcePlan), dockerapp.RiskHostMount) {
		t.Fatalf("PlanFromSource treated ./ as host mount: %#v", sourcePlan)
	}

	auditor := dockerapp.AuditorFunc(func(dockerapp.AuditRecord) {})
	runtime := newLifecycleRuntime()
	spec := dockerapp.ComposeDeploySpec{AppID: "media", Generation: "generation-1", Compose: compose, WorkDirRoot: root}
	apps, err := dockerapp.DeployComposeApp(context.Background(), nil, spec, dockerapp.EngineObservation{Installed: true, Version: "27.1.1"}, runtime, auditor)
	if err != nil || len(apps) != 1 {
		t.Fatalf("relative bind deploy err=%v apps=%#v", err, apps)
	}
	if apps[0].WorkDir != "" {
		t.Fatalf("management-face deploy materialized workdir %q", apps[0].WorkDir)
	}
	if _, err := os.Stat(filepath.Join(root, "media", dockerapp.ComposeFileName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("management-face deploy wrote Agent workspace: %v", err)
	}

	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "compose", payload); err != nil {
		t.Fatal(err)
	}

	workdir := filepath.Join(root, "media")
	if _, err := os.Stat(filepath.Join(workdir, dockerapp.ComposeFileName)); err != nil {
		t.Fatalf("compose file: %v", err)
	}
	dataDir := filepath.Join(workdir, "data")
	info, err := os.Stat(dataDir)
	if err != nil || !info.IsDir() {
		t.Fatalf("data dir = %#v err=%v", info, err)
	}
	binds, err := dockerapp.ResolveComposeBinds(workdir, compose)
	if err != nil {
		t.Fatal(err)
	}

	dataBind := findVolumeBind(binds, "/data")
	if !dataBind.Relative || dataBind.HostPath != dataDir {
		t.Fatalf("container /data bind = %#v want host %q", dataBind, dataDir)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "note.txt"), []byte("from-agent"), 0o644); err != nil {
		t.Fatal(err)
	}
	visible, err := os.ReadFile(filepath.Join(dataBind.HostPath, "note.txt"))
	if err != nil || string(visible) != "from-agent" {
		t.Fatalf("workdir data file visible via /data mapping: %q err=%v", visible, err)
	}

	configHost := filepath.Join(workdir, "config.yml")
	writePayload, err := json.Marshal(map[string]any{
		"action": "write", "app_id": "media", "path": "config.yml", "content": []byte("listen: 80\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "files", writePayload); err != nil {
		t.Fatal(err)
	}
	configBind := findVolumeBind(binds, "/app/config.yml")
	if !configBind.Relative || configBind.HostPath != configHost {
		t.Fatalf("container file bind = %#v want host %q", configBind, configHost)
	}
	content, err := os.ReadFile(configBind.HostPath)
	if err != nil || string(content) != "listen: 80\n" {
		t.Fatalf("container file content = %q err=%v", content, err)
	}
	onDisk, err := os.ReadFile(filepath.Join(workdir, dockerapp.ComposeFileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != compose {
		t.Fatalf("applied compose rewrote relative ./ binds: %s", onDisk)
	}
	applied, err := dockerapp.ResolveComposeBinds(workdir, string(onDisk))
	if err != nil {
		t.Fatal(err)
	}
	appliedConfig := findVolumeBind(applied, "/app/config.yml")
	if !appliedConfig.Relative || filepath.Clean(appliedConfig.HostPath) != filepath.Clean(configHost) {
		t.Fatalf("relative ./config.yml did not resolve to AppWorkDir: %#v yaml=%s", appliedConfig, onDisk)
	}
	if filepath.Clean(appliedConfig.Source) == filepath.Clean(configHost) {
		t.Fatalf("applied compose rewrote ./config.yml to sandbox path: %#v yaml=%s", appliedConfig, onDisk)
	}
	readPayload, err := json.Marshal(map[string]any{"action": "read", "app_id": "media", "path": "config.yml"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := controller.Call(context.Background(), "generation-1", "files", readPayload)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Content []byte `json:"content"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil || string(decoded.Content) != "listen: 80\n" {
		t.Fatalf("files read=%q err=%v", raw, err)
	}
}

func TestRelativeBindLongFormIsNotHostMount(t *testing.T) {
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - type: bind",
		"        source: ./data",
		"        target: /data",
		"",
	}, "\n")
	plan, err := dockerapp.PlanFromSource(dockerapp.ManageSpec{AppID: "media", Generation: "generation-1", Source: compose})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Services) != 1 || len(plan.Services[0].HostMounts) != 0 || !stringSetEqual(plan.Services[0].RelativeBinds, []string{"./data:/data"}) {
		t.Fatalf("long-form relative bind = %#v", plan.Services)
	}
	if hasRiskKind(mustPreview(t, plan), dockerapp.RiskHostMount) {
		t.Fatal("long-form ./ bind required host-mount confirmation")
	}
}

func TestControllerCallFilesRejectsAbsolutePath(t *testing.T) {
	root := t.TempDir()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "config.yaml")
	if err := os.WriteFile(outsideFile, []byte("outside-original"), 0o644); err != nil {
		t.Fatal(err)
	}
	siblingDir := filepath.Join(root, "other")
	if err := os.MkdirAll(siblingDir, 0o755); err != nil {
		t.Fatal(err)
	}
	siblingFile := filepath.Join(siblingDir, "secret.txt")
	if err := os.WriteFile(siblingFile, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		UIWorkDirRoot: root,
		CommandRunner: dockerapp.CommandRunnerFunc(func(context.Context, string, string, ...string) ([]byte, error) {
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	compose := strings.Join([]string{
		"services:",
		"  komga:",
		"    image: gotson/komga:1.0",
		"    volumes:",
		"      - /mnt/data/komga:/config",
		"      - ./config.yaml:/app/config.yaml",
		"",
	}, "\n")
	applyPayload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "komga", "compose": compose})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "compose", applyPayload); err != nil {
		t.Fatal(err)
	}
	composePath := filepath.Join(root, "komga", dockerapp.ComposeFileName)
	onDisk, err := os.ReadFile(composePath)
	if err != nil {
		t.Fatalf("compose YAML err=%v", err)
	}
	if !strings.Contains(string(onDisk), "/mnt/data/komga") {
		t.Fatal("absolute host volume was stripped from compose YAML")
	}
	configPath := filepath.Join(root, "komga", "config.yaml")
	if string(onDisk) != compose {
		t.Fatalf("applied compose rewrote relative ./ binds: %s", onDisk)
	}
	applied, err := dockerapp.ResolveComposeBinds(filepath.Join(root, "komga"), string(onDisk))
	if err != nil {
		t.Fatal(err)
	}
	appliedConfig := findVolumeBind(applied, "/app/config.yaml")
	if !appliedConfig.Relative || filepath.Clean(appliedConfig.HostPath) != filepath.Clean(configPath) {
		t.Fatalf("relative ./config.yaml did not resolve to AppWorkDir: %#v yaml=%s", appliedConfig, onDisk)
	}
	if filepath.Clean(appliedConfig.Source) == filepath.Clean(configPath) {
		t.Fatalf("applied compose rewrote ./config.yaml to sandbox path: %#v yaml=%s", appliedConfig, onDisk)
	}

	writePayload, err := json.Marshal(map[string]any{
		"action": "write", "app_id": "komga", "path": "config.yaml", "content": []byte("port: 25600\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "files", writePayload); err != nil {
		t.Fatal(err)
	}
	relative, err := os.ReadFile(filepath.Join(root, "komga", "config.yaml"))
	if err != nil || string(relative) != "port: 25600\n" {
		t.Fatalf("relative write=%q err=%v", relative, err)
	}

	absOutside, err := filepath.Abs(outsideFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/mnt/data/komga/config.yaml",
		absOutside,
		"..",
		"../other/secret.txt",
		"data/../../other/secret.txt",
	} {
		payload, err := json.Marshal(map[string]any{
			"action": "write", "app_id": "komga", "path": path, "content": []byte("escaped"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", "files", payload); err == nil {
			t.Fatalf("files write path %q succeeded", path)
		}
		payload, err = json.Marshal(map[string]any{"action": "read", "app_id": "komga", "path": path})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", "files", payload); err == nil {
			t.Fatalf("files read path %q succeeded", path)
		}
		payload, err = json.Marshal(map[string]any{"action": "delete", "app_id": "komga", "path": path})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := controller.Call(context.Background(), "generation-1", "files", payload); err == nil {
			t.Fatalf("files delete path %q succeeded", path)
		}
	}

	outside, err := os.ReadFile(outsideFile)
	if err != nil || string(outside) != "outside-original" {
		t.Fatalf("outside file mutated=%q err=%v", outside, err)
	}
	sibling, err := os.ReadFile(siblingFile)
	if err != nil || string(sibling) != "keep" {
		t.Fatalf("sibling file mutated=%q err=%v", sibling, err)
	}
	if _, err := os.Stat(filepath.Join(root, "komga", "mnt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("absolute path was materialized inside the app workdir")
	}
	unchangedCompose, err := os.ReadFile(composePath)
	if err != nil || string(unchangedCompose) != string(onDisk) {
		t.Fatalf("files rewrote compose YAML=%q err=%v", unchangedCompose, err)
	}
	if !strings.Contains(string(unchangedCompose), "/mnt/data/komga") {
		t.Fatal("files stripped the absolute host volume")
	}
}

func TestRelativeFilesStayInAppWorkDirWhenPluginAppWorkdirSet(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NRE_PLUGIN_APP_WORKDIR", root)
	var composeDir string
	controller, err := dockerapp.NewController(dockerapp.ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact",
		CommandRunner: dockerapp.CommandRunnerFunc(func(_ context.Context, dir, _ string, _ ...string) ([]byte, error) {
			composeDir = dir
			return []byte("ok"), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - ./config.yml:/app/config.yml",
		"",
	}, "\n")
	applyPayload, err := json.Marshal(map[string]any{"action": "apply", "app_id": "media", "compose": compose})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "compose", applyPayload); err != nil {
		t.Fatal(err)
	}
	workdir, err := dockerapp.AppWorkDir(root, "media")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(composeDir) != filepath.Clean(workdir) {
		t.Fatalf("compose project dir = %q want AppWorkDir %q", composeDir, workdir)
	}
	writePayload, err := json.Marshal(map[string]any{
		"action": "write", "app_id": "media", "path": "config.yml", "content": []byte("listen: 80\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Call(context.Background(), "generation-1", "files", writePayload); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(workdir, "config.yml")
	content, err := os.ReadFile(configPath)
	if err != nil || string(content) != "listen: 80\n" {
		t.Fatalf("relative file = %q err=%v", content, err)
	}
	onDisk, err := os.ReadFile(filepath.Join(workdir, dockerapp.ComposeFileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(onDisk) != compose {
		t.Fatalf("applied compose rewrote relative ./ binds: %s", onDisk)
	}
	binds, err := dockerapp.ResolveComposeBinds(workdir, string(onDisk))
	if err != nil {
		t.Fatal(err)
	}
	configBind := findVolumeBind(binds, "/app/config.yml")
	if !configBind.Relative || filepath.Clean(configBind.HostPath) != filepath.Clean(configPath) {
		t.Fatalf("relative ./config.yml did not resolve to AppWorkDir: %#v yaml=%s", configBind, onDisk)
	}
	if filepath.Clean(configBind.Source) == filepath.Clean(configPath) {
		t.Fatalf("applied compose rewrote ./config.yml to sandbox path: %#v yaml=%s", configBind, onDisk)
	}
}

func TestAbsoluteAndParentBindsRemainHostMounts(t *testing.T) {
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - /host:/data",
		"      - ../escape:/escape",
		"      - ./data:/var/data",
		"",
	}, "\n")
	plan, _, err := dockerapp.ParseComposeDocument(compose, "media", "generation-1", "")
	if err != nil {
		t.Fatal(err)
	}
	service := plan.Services[0]
	if !stringSetEqual(service.RelativeBinds, []string{"./data:/var/data"}) {
		t.Fatalf("relative binds = %#v", service.RelativeBinds)
	}
	if !stringSetEqual(service.HostMounts, []string{"/host:/data", "../escape:/escape"}) {
		t.Fatalf("host mounts = %#v", service.HostMounts)
	}
	preview := mustPreview(t, plan)
	if !hasRiskKind(preview, dockerapp.RiskHostMount) {
		t.Fatalf("absolute/parent binds lost host-mount risk: %#v", preview.Items)
	}
}

func TestClassifyComposeMountsIntegration(t *testing.T) {
	compose := strings.Join([]string{
		"services:",
		"  web:",
		"    image: nginx:1.27",
		"    volumes:",
		"      - ./data:/data",
		"      - type: bind",
		"        source: ./cfg/app.yaml",
		"        target: /etc/app.yaml",
		"      - cache:/var/cache",
		"      - /srv/media:/media:ro",
		"",
	}, "\n")
	mounts, err := dockerapp.ClassifyComposeMounts(compose)
	if err != nil {
		t.Fatalf("ClassifyComposeMounts err=%v", err)
	}
	want := []dockerapp.ComposeMount{
		{Service: "web", Source: "./data", Target: "/data", Kind: dockerapp.ComposeMountRelative, WorkspacePath: "data"},
		{Service: "web", Source: "./cfg/app.yaml", Target: "/etc/app.yaml", Kind: dockerapp.ComposeMountRelative, WorkspacePath: "cfg/app.yaml"},
		{Service: "web", Source: "cache", Target: "/var/cache", Kind: dockerapp.ComposeMountNamed},
		{Service: "web", Source: "/srv/media", Target: "/media", Kind: dockerapp.ComposeMountHost},
	}
	if len(mounts) != len(want) {
		t.Fatalf("mounts=%#v want=%#v", mounts, want)
	}
	for i := range want {
		if mounts[i] != want[i] {
			t.Fatalf("mounts[%d]=%#v want=%#v", i, mounts[i], want[i])
		}
	}
}

func mustPreview(t *testing.T, plan dockerapp.ComposePlan) dockerapp.RiskPreview {
	t.Helper()
	preview, err := dockerapp.PreviewCompose(plan)
	if err != nil {
		t.Fatal(err)
	}
	return preview
}

func hasRiskKind(preview dockerapp.RiskPreview, kind dockerapp.RiskKind) bool {
	for _, item := range preview.Items {
		if item.Kind == kind {
			return true
		}
	}
	return false
}

func findVolumeBind(binds []dockerapp.VolumeBind, containerPath string) dockerapp.VolumeBind {
	for _, bind := range binds {
		if bind.ContainerPath == containerPath {
			return bind
		}
	}
	return dockerapp.VolumeBind{}
}
