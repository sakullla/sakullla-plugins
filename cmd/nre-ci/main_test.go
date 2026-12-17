package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/sakullla/sakullla-plugins/internal/ci/performance"
	"github.com/sakullla/sakullla-plugins/internal/pluginmanifest"
	"github.com/sakullla/sakullla-plugins/internal/sdklock"
	acceleratorsources "github.com/sakullla/sakullla-plugins/plugins/accelerator-sources"
	cloudflaredns "github.com/sakullla/sakullla-plugins/plugins/cloudflare-dns"
	dockerapp "github.com/sakullla/sakullla-plugins/plugins/docker-app"
	"github.com/sakullla/sakullla-plugins/plugins/doh"
	ippolicy "github.com/sakullla/sakullla-plugins/plugins/ip-policy"
	ratelimit "github.com/sakullla/sakullla-plugins/plugins/rate-limit"
	reversel4 "github.com/sakullla/sakullla-plugins/plugins/reverse-l4"
	shadowsocksserver "github.com/sakullla/sakullla-plugins/plugins/shadowsocks-server"
	"github.com/sakullla/sakullla-plugins/plugins/waf"
	"github.com/sakullla/sakullla-plugins/plugins/webdav"
)

func TestReproducibleCLIUsesCurrentWorktreeAndRunsTwice(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "input.txt"), []byte("uncommitted input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(t.TempDir(), "trace.txt")
	t.Setenv("SAKULLA_NRE_CI_REPRO_HELPER", trace)
	if err := run(context.Background(), []string{
		"reproducible", "--root", root, "--output", "target/out", "--",
		os.Args[0], "-test.run=TestNRECIMainReproducibleHelperProcess",
	}); err != nil {
		t.Fatal(err)
	}

	encoded, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	records := strings.Split(strings.TrimSpace(string(encoded)), "\n")
	if len(records) != 2 {
		t.Fatalf("CLI target execution count = %d, want 2: %q", len(records), records)
	}
	wantRoot, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	for index, record := range records {
		fields := strings.Split(record, "\x00")
		if len(fields) != 3 {
			t.Fatalf("execution %d trace is malformed: %q", index+1, record)
		}
		if fields[0] != wantRoot {
			t.Errorf("execution %d worktree = %q, want %q", index+1, fields[0], wantRoot)
		}
		if fields[1] != filepath.Join(wantRoot, "target", "nre-ci", "cache", "reproducible", "go-build") {
			t.Errorf("execution %d Go cache = %q", index+1, fields[1])
		}
		if fields[2] != filepath.Join(wantRoot, "target", "nre-ci", "cache", "reproducible", "cargo-target") {
			t.Errorf("execution %d Cargo target = %q", index+1, fields[2])
		}
	}
	if contents, err := os.ReadFile(filepath.Join(root, "target", "out", "artifact.bin")); err != nil || string(contents) != "stable" {
		t.Fatalf("retained CLI artifact = %q, %v", contents, err)
	}
}

func TestNRECIMainReproducibleHelperProcess(t *testing.T) {
	trace := os.Getenv("SAKULLA_NRE_CI_REPRO_HELPER")
	if trace == "" {
		return
	}
	workingDirectory, err := os.Getwd()
	if err != nil {
		os.Exit(2)
	}
	record := strings.Join([]string{workingDirectory, os.Getenv("GOCACHE"), os.Getenv("CARGO_TARGET_DIR")}, "\x00") + "\n"
	file, err := os.OpenFile(trace, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		os.Exit(2)
	}
	if _, err := file.WriteString(record); err != nil || file.Close() != nil {
		os.Exit(2)
	}
	countPath := filepath.Join("target", "nre-ci-reproducible-main-count")
	if err := os.MkdirAll(filepath.Dir(countPath), 0o755); err != nil {
		os.Exit(2)
	}
	execution := 1
	if encoded, err := os.ReadFile(countPath); err == nil {
		execution, err = strconv.Atoi(strings.TrimSpace(string(encoded)))
		if err != nil {
			os.Exit(2)
		}
		execution++
	} else if !os.IsNotExist(err) {
		os.Exit(2)
	}
	if err := os.WriteFile(countPath, []byte(strconv.Itoa(execution)), 0o644); err != nil {
		os.Exit(2)
	}
	output := filepath.Join("target", "out")
	if err := os.MkdirAll(output, 0o755); err != nil {
		os.Exit(2)
	}
	if err := os.WriteFile(filepath.Join(output, "artifact.bin"), []byte("stable"), 0o644); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestOfficialReleasePluginIDsIncludeAllOfficialPlugins(t *testing.T) {
	policyPlugins := []string{"ip-policy", "rate-limit", "waf"}
	otherPlugins := []string{
		"accelerator-sources",
		"cloudflare-dns",
		"docker-app",
		"doh",
		"reverse-l4",
		"shadowsocks-server",
		"webdav",
	}
	all := append(append([]string{}, otherPlugins...), policyPlugins...)
	sort.Strings(all)
	sampleOmitted := map[string]struct{}{
		"ip-policy":  {},
		"rate-limit": {},
		"waf":        {},
	}
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		ids     []string
		omitted map[string]struct{}
		want    []string
		wantErr string
	}{
		{name: "official release includes all ten plugins", ids: all, omitted: officialReleaseOmittedIDs, want: all},
		{name: "custom omit map filters specified plugins", ids: all, omitted: sampleOmitted, want: otherPlugins},
		{name: "empty after filter fails", ids: policyPlugins, omitted: sampleOmitted, wantErr: "no plugin manifests found"},
		{name: "empty discovery fails", ids: nil, omitted: officialReleaseOmittedIDs, wantErr: "no plugin manifests found"},
		{name: "nre-ci all keeps every official plugin", ids: all, omitted: nil, want: all},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := filterPluginIDs(append([]string{}, test.ids...), test.omitted)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("filterPluginIDs error = %v, want %q", err, test.wantErr)
				}
				if got != nil {
					t.Fatalf("filterPluginIDs ids = %v, want nil", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("filterPluginIDs ids = %v, want %v", got, test.want)
			}
			for index, id := range test.want {
				if got[index] != id {
					t.Fatalf("filterPluginIDs ids = %v, want %v", got, test.want)
				}
			}
		})
	}
	if len(officialReleaseOmittedIDs) != 0 {
		t.Fatalf("officialReleaseOmittedIDs size = %d, want 0 (%v)", len(officialReleaseOmittedIDs), officialReleaseOmittedIDs)
	}
	for _, id := range all {
		if _, err := pluginArtifactSpecFor(repositoryRoot, id); err != nil {
			t.Fatalf("pluginArtifactSpecFor(%q) = %v", id, err)
		}
	}
}

func TestBuildAllForReleasePassesOfficialOmitSet(t *testing.T) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	passed := map[string]bool{}
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Name == nil || (function.Name.Name != "buildAll" && function.Name.Name != "buildAllForRelease") {
			continue
		}
		ast.Inspect(function.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			ident, ok := call.Fun.(*ast.Ident)
			if !ok || ident.Name != "buildAllWithManifests" || len(call.Args) == 0 {
				return true
			}
			last, ok := call.Args[len(call.Args)-1].(*ast.Ident)
			passed[function.Name.Name] = ok && last.Name == "officialReleaseOmittedIDs"
			return true
		})
	}
	if !passed["buildAllForRelease"] {
		t.Fatal("buildAllForRelease did not pass officialReleaseOmittedIDs into buildAllWithManifests")
	}
	if passed["buildAll"] {
		t.Fatal("buildAll passed officialReleaseOmittedIDs into buildAllWithManifests")
	}
}

func TestRPCPluginBinaryIdentityMatchesManifest(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		id, binaryID, binaryVersion string
	}{
		{"accelerator-sources", acceleratorsources.PluginID, acceleratorsources.PluginVersion},
		{"cloudflare-dns", cloudflaredns.PluginID, cloudflaredns.PluginVersion},
		{"docker-app", dockerapp.PluginID, dockerapp.PluginVersion},
		{"doh", doh.PluginID, doh.PluginVersion},
		{"ip-policy", ippolicy.PluginID, ippolicy.PluginVersion},
		{"rate-limit", ratelimit.PluginID, ratelimit.PluginVersion},
		{"reverse-l4", reversel4.PluginID, reversel4.PluginVersion},
		{"shadowsocks-server", shadowsocksserver.PluginID, shadowsocksserver.PluginVersion},
		{"waf", waf.PluginID, waf.PluginVersion},
		{"webdav", webdav.PluginID, webdav.PluginVersion},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			manifest, err := pluginmanifest.Load(filepath.Join(repositoryRoot, "plugins", test.id, "plugin.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if test.binaryID != manifest.ID || test.binaryVersion != manifest.Version {
				t.Fatalf("binary identity %s@%s does not match manifest %s@%s", test.binaryID, test.binaryVersion, manifest.ID, manifest.Version)
			}
		})
	}
}

func TestPluginGateRequiresHostCapabilitiesBeforeBuild(t *testing.T) {
	lock := sdklock.Lock{
		SchemaVersion: 1,
		Repository: sdklock.Repository{
			URL:    "https://example.invalid/sdk.git",
			Commit: strings.Repeat("a", 40),
		},
		SDK: sdklock.SDK{
			ModulePath:      "github.com/sakullla/nginx-reverse-emby/plugin-sdk",
			ModuleDirectory: "plugin-sdk",
			PackagePath:     "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go",
			ContractTreeOID: strings.Repeat("b", 40),
		},
		Artifacts: sdklock.Artifacts{
			DescriptorSetSHA256:  strings.Repeat("c", 64),
			PluginSchemaSHA256:   strings.Repeat("2", 64),
			PolicyProtoSHA256:    strings.Repeat("d", 64),
			RPCProtoSHA256:       strings.Repeat("e", 64),
			CanonicalGuestSHA256: strings.Repeat("f", 64),
			ValidatorTreeOID:     strings.Repeat("1", 40),
		},
		RequiredCapabilities: []sdklock.Capability{{
			ID:            "policy.trusted-source",
			MissingReason: "fixture capability is unavailable",
		}},
	}
	lock.CapabilityContractSHA256 = sdklock.CapabilityDigest(lock.RequiredCapabilities)
	encoded, err := json.Marshal(lock)
	if err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(t.TempDir(), "sdk.lock.json")
	if err := os.WriteFile(lockPath, encoded, 0o600); err != nil {
		t.Fatal(err)
	}

	verified := false
	buildSentinel := errors.New("required host capabilities are unavailable")
	err = checkPluginWithVerifier(context.Background(), []string{"--id", "waf", "--sdk-lock", lockPath}, func(_ context.Context, got sdklock.Lock, requireHostCapabilities bool, _ string) (sdklock.Verification, error) {
		verified = true
		if !requireHostCapabilities {
			t.Fatal("plugin command disabled the required Host capability gate")
		}
		if got.Repository.Commit != lock.Repository.Commit {
			t.Fatal("plugin command did not load the reachable fixture lock")
		}
		return sdklock.Verification{}, buildSentinel
	})
	if !verified || !errors.Is(err, buildSentinel) || !strings.Contains(err.Error(), "SDK release gate") {
		t.Fatalf("plugin command did not fail at the SDK capability gate before build: %v", err)
	}
}

func TestRemoveModuleSumsDropsOnlySelectedModule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "go.sum")
	const module = "example.invalid/sdk"
	input := module + " v1.0.0 h1:old\nother.invalid/module v1.0.0 h1:keep\n" + module + " v1.0.0/go.mod h1:oldmod\n"
	if err := os.WriteFile(path, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := removeModuleSums(path, module); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "other.invalid/module v1.0.0 h1:keep\n" {
		t.Fatalf("filtered go.sum = %q, %v", data, err)
	}
}

func TestPluginReverseL4PostGateBuildsAndValidatesRPCArtifact(t *testing.T) {
	lockPath, err := filepath.Abs(filepath.Join("..", "..", "sdk.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	verified := false
	err = checkPluginWithVerifier(context.Background(), []string{"--id", "reverse-l4", "--sdk-lock", lockPath}, func(_ context.Context, _ sdklock.Lock, requireHostCapabilities bool, _ string) (sdklock.Verification, error) {
		verified = true
		if !requireHostCapabilities {
			t.Fatal("RPC plugin bypassed SDK capability gate")
		}
		return sdklock.Verification{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !verified {
		t.Fatal("SDK verifier was not invoked")
	}
	// buildRPCArtifact always cross-builds the extensionless linux-amd64
	// plugin entry, so the deterministic output name never carries a host
	// executable suffix.
	if info, err := os.Stat(filepath.Join("..", "..", "target", "nre-ci", "reverse-l4", "reverse-l4")); err != nil || info.IsDir() {
		t.Fatalf("deterministic RPC artifact output missing: %v", err)
	}
}

func TestPluginArtifactSourceLayoutIsStrictAndRuntimeSpecific(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		id           string
		kind         pluginArtifactKind
		sourceNeedle string
		packageName  string
	}{
		{id: "reverse-l4", kind: artifactRPCService, sourceNeedle: "reverse-l4/cmd/reverse-l4"},
		{id: "docker-app", kind: artifactRPCService, sourceNeedle: "docker-app/cmd/docker-app"},
		{id: "accelerator-sources", kind: artifactRPCService, sourceNeedle: "accelerator-sources/cmd/accelerator-sources"},
		{id: "doh", kind: artifactRPCService, sourceNeedle: "doh/cmd/doh"},
		{id: "cloudflare-dns", kind: artifactRPCService, sourceNeedle: "cloudflare-dns/cmd/cloudflare-dns"},
		{id: "shadowsocks-server", kind: artifactRPCService, sourceNeedle: "shadowsocks-server/cmd/shadowsocks-server"},
		{id: "webdav", kind: artifactRPCService, sourceNeedle: "webdav/cmd/webdav"},
		{id: "waf", kind: artifactRPCService, sourceNeedle: "waf/cmd/waf", packageName: "sakullla-waf"},
		{id: "ip-policy", kind: artifactRPCService, sourceNeedle: "ip-policy/cmd/ip-policy", packageName: "sakullla-ip-policy"},
		{id: "rate-limit", kind: artifactRPCService, sourceNeedle: "rate-limit/cmd/rate-limit", packageName: "sakullla-rate-limit"},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			spec, err := pluginArtifactSpecFor(repositoryRoot, test.id)
			if err != nil || spec.kind != test.kind || (test.sourceNeedle != "" && !strings.Contains(spec.sourcePath, test.sourceNeedle)) || spec.packageName != test.packageName {
				t.Fatalf("artifact spec = %#v err=%v", spec, err)
			}
		})
	}
	if _, err := pluginArtifactSpecFor(repositoryRoot, "unmapped-plugin"); err == nil {
		t.Fatal("unknown plugin source layout was accepted")
	}
}

func TestPluginReverseL4ManifestDriftFailsClosed(t *testing.T) {
	for _, test := range []struct {
		name, id, kind, abi, entry, needle string
	}{
		{name: "id", id: "other", kind: "rpc-service", abi: "nre:rpc/v1", entry: "reverse-l4", needle: "manifest id"},
		{name: "kind", id: "reverse-l4", kind: "wasm-policy", abi: "nre:rpc/v1", entry: "reverse-l4", needle: "runtime kind"},
		{name: "abi", id: "reverse-l4", kind: "rpc-service", abi: "nre:rpc/v2", entry: "reverse-l4", needle: "ABI"},
		{name: "entry", id: "reverse-l4", kind: "rpc-service", abi: "nre:rpc/v1", entry: "other", needle: "entry"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeRPCManifest(t, root, "reverse-l4", test.id, test.kind, test.abi, test.entry)
			_, err := pluginArtifactSpecFor(root, "reverse-l4")
			if err == nil || !strings.Contains(err.Error(), test.needle) {
				t.Fatalf("manifest drift error = %v", err)
			}
		})
	}
}

func TestPluginWAFAllowlistRequiresControlPlaneRPCWithNestedWASM(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := pluginArtifactSpecFor(repositoryRoot, "waf")
	if err != nil {
		t.Fatal(err)
	}
	if spec.kind != artifactRPCService || spec.artifactName != "waf" || spec.packageName != "sakullla-waf" || !strings.Contains(spec.sourcePath, "waf/cmd/waf") {
		t.Fatalf("waf dual-face spec = %#v", spec)
	}

	for _, test := range []struct {
		name   string
		mutate func(map[string]any)
		needle string
	}{
		{name: "kind", mutate: func(document map[string]any) {
			runtime := document["runtime"].(map[string]any)
			runtime["kind"] = "wasm-policy"
			runtime["abi"] = "nre:policy/v1"
			runtime["entry"] = "artifacts/waf.wasm"
		}, needle: "runtime kind"},
		{name: "host-scope", mutate: func(document map[string]any) {
			document["runtime"].(map[string]any)["host_scope"] = "agent"
		}, needle: "control-plane"},
		{name: "policy-kind", mutate: func(document map[string]any) {
			document["runtime"].(map[string]any)["policy_kind"] = "ip"
		}, needle: "policy_kind"},
		{name: "nested-policy", mutate: func(document map[string]any) {
			delete(document["runtime"].(map[string]any), "policy")
		}, needle: "nested Agent wasm-policy"},
		{name: "wasm-entry", mutate: func(document map[string]any) {
			document["runtime"].(map[string]any)["policy"].(map[string]any)["entry"] = "artifacts/other.wasm"
		}, needle: "assets/waf.wasm or artifacts/waf.wasm"},
		{name: "native-artifact", mutate: func(document map[string]any) {
			document["artifacts"] = []map[string]any{{"path": "artifacts/waf.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"}}
		}, needle: "native executable plus wasm artifacts"},
		{name: "wasm-artifact", mutate: func(document map[string]any) {
			document["artifacts"] = []map[string]any{{"path": "artifacts/linux-amd64/waf", "sha256": strings.Repeat("a", 64), "size": 1, "mode": "executable", "goos": "linux", "goarch": "amd64"}}
		}, needle: "native executable plus wasm artifacts"},
		{name: "policy-stage", mutate: func(document map[string]any) {
			document["extension_points"] = []string{"ui.route"}
		}, needle: "omit ui.route"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeWAFDualFaceManifest(t, root, test.mutate)
			_, err := pluginArtifactSpecFor(root, "waf")
			if err == nil || !strings.Contains(err.Error(), test.needle) {
				t.Fatalf("waf allowlist error = %v", err)
			}
		})
	}
}

func TestPluginIPPolicyAllowlistRequiresControlPlaneRPCWithNestedWASM(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := pluginArtifactSpecFor(repositoryRoot, "ip-policy")
	if err != nil {
		t.Fatal(err)
	}
	if spec.kind != artifactRPCService || spec.artifactName != "ip-policy" || spec.packageName != "sakullla-ip-policy" || !strings.Contains(spec.sourcePath, "ip-policy/cmd/ip-policy") {
		t.Fatalf("ip-policy dual-face spec = %#v", spec)
	}
	for _, test := range []struct {
		name   string
		mutate func(map[string]any)
		needle string
	}{
		{name: "host-scope", mutate: func(document map[string]any) { document["runtime"].(map[string]any)["host_scope"] = "agent" }, needle: "control-plane"},
		{name: "policy-kind", mutate: func(document map[string]any) { document["runtime"].(map[string]any)["policy_kind"] = "waf" }, needle: "policy_kind"},
		{name: "nested-policy", mutate: func(document map[string]any) { delete(document["runtime"].(map[string]any), "policy") }, needle: "nested Agent wasm-policy"},
		{name: "wasm-entry", mutate: func(document map[string]any) {
			document["runtime"].(map[string]any)["policy"].(map[string]any)["entry"] = "artifacts/other.wasm"
		}, needle: "artifacts/ip-policy.wasm"},
		{name: "native-artifact", mutate: func(document map[string]any) {
			document["artifacts"] = []map[string]any{{"path": "artifacts/ip-policy.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"}}
		}, needle: "native executable plus wasm artifacts"},
		{name: "policy-stage", mutate: func(document map[string]any) { document["extension_points"] = []string{"ui.route", "http.request"} }, needle: "http.request/l4.accept"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeIPPolicyDualFaceManifest(t, root, test.mutate)
			_, err := pluginArtifactSpecFor(root, "ip-policy")
			if err == nil || !strings.Contains(err.Error(), test.needle) {
				t.Fatalf("ip-policy allowlist error = %v", err)
			}
		})
	}
}

func TestPluginRateLimitAllowlistRequiresControlPlaneRPCWithNestedWASM(t *testing.T) {
	repositoryRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	spec, err := pluginArtifactSpecFor(repositoryRoot, "rate-limit")
	if err != nil {
		t.Fatal(err)
	}
	if spec.kind != artifactRPCService || spec.artifactName != "rate-limit" || spec.packageName != "sakullla-rate-limit" || !strings.Contains(spec.sourcePath, "rate-limit/cmd/rate-limit") {
		t.Fatalf("rate-limit dual-face spec = %#v", spec)
	}
	for _, test := range []struct {
		name   string
		mutate func(map[string]any)
		needle string
	}{
		{name: "host-scope", mutate: func(document map[string]any) { document["runtime"].(map[string]any)["host_scope"] = "agent" }, needle: "control-plane"},
		{name: "policy-kind", mutate: func(document map[string]any) { document["runtime"].(map[string]any)["policy_kind"] = "waf" }, needle: "policy_kind"},
		{name: "nested-policy", mutate: func(document map[string]any) { delete(document["runtime"].(map[string]any), "policy") }, needle: "nested Agent wasm-policy"},
		{name: "wasm-entry", mutate: func(document map[string]any) {
			document["runtime"].(map[string]any)["policy"].(map[string]any)["entry"] = "artifacts/other.wasm"
		}, needle: "artifacts/rate-limit.wasm"},
		{name: "native-artifact", mutate: func(document map[string]any) {
			document["artifacts"] = []map[string]any{{"path": "artifacts/rate-limit.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"}}
		}, needle: "native executable plus wasm artifacts"},
		{name: "policy-stage", mutate: func(document map[string]any) { document["extension_points"] = []string{"ui.route", "http.request"} }, needle: "http.request/l4.accept"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeRateLimitDualFaceManifest(t, root, test.mutate)
			_, err := pluginArtifactSpecFor(root, "rate-limit")
			if err == nil || !strings.Contains(err.Error(), test.needle) {
				t.Fatalf("rate-limit allowlist error = %v", err)
			}
		})
	}
}

func TestCargoTargetDirectoryFollowsCargoEnvironment(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CARGO_TARGET_DIR", "")
	if got, want := cargoTargetDirectory(root), filepath.Join(root, "target"); got != want {
		t.Fatalf("default Cargo target = %q, want %q", got, want)
	}
	absolute := filepath.Join(t.TempDir(), "cargo-output")
	t.Setenv("CARGO_TARGET_DIR", absolute)
	if got := cargoTargetDirectory(root); got != absolute {
		t.Fatalf("absolute Cargo target = %q, want %q", got, absolute)
	}
	t.Setenv("CARGO_TARGET_DIR", "cache/cargo")
	if got, want := cargoTargetDirectory(root), filepath.Join(root, "cache", "cargo"); got != want {
		t.Fatalf("relative Cargo target = %q, want %q", got, want)
	}
}

func TestReleaseStagingCreatesMissingOutputParent(t *testing.T) {
	output := filepath.Join(t.TempDir(), "missing", "nested", "candidate")
	staging, err := makeReleaseStaging(output)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(staging)
	if filepath.Dir(staging) != filepath.Dir(output) {
		t.Fatalf("release staging = %q, want parent %q", staging, filepath.Dir(output))
	}
}

func TestReleaseManifestUsesGeneratedArtifactMetadataWithoutRewritingSource(t *testing.T) {
	root := t.TempDir()
	writeRPCManifest(t, root, "reverse-l4", "reverse-l4", "rpc-service", "nre:rpc/v1", "reverse-l4")
	source := filepath.Join(root, "plugins", "reverse-l4", "plugin.yaml")
	if err := os.WriteFile(filepath.Join(filepath.Dir(source), "config.schema.json"), []byte(`{"type":"object"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	artifactDirectory := filepath.Join(root, "target", "nre-ci", "reverse-l4")
	if err := os.MkdirAll(artifactDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(artifactDirectory, "reverse-l4")
	if err := os.WriteFile(artifact, []byte("workflow artifact"), 0o755); err != nil {
		t.Fatal(err)
	}
	trust := testReleaseTrust(t)
	metadata, err := releaseManifest(source, "reverse-l4", pluginArtifactSpec{kind: artifactRPCService}, artifact, &trust)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := metadata.manifest, filepath.Join(artifactDirectory, "plugin.yaml"); got != want {
		t.Fatalf("generated manifest path = %q, want %q", got, want)
	}
	if current, err := os.ReadFile(source); err != nil || !bytes.Equal(current, original) {
		t.Fatalf("source manifest changed: %v", err)
	}
	generated, err := pluginmanifest.Load(metadata.manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := pluginmanifest.ValidateSource(generated, filepath.Dir(source), "reverse-l4", artifact); err != nil {
		t.Fatalf("generated manifest does not bind workflow artifact: %v", err)
	}
	if want := trust.ManifestSignature(); generated.Signature != want {
		t.Fatalf("generated manifest signer = %+v, want %+v", generated.Signature, want)
	}
}

func TestReleaseManifestKeepsWAFNativeAndWASMArtifacts(t *testing.T) {
	root := t.TempDir()
	writeWAFDualFaceManifest(t, root, nil)
	source := filepath.Join(root, "plugins", "waf", "plugin.yaml")
	if err := os.WriteFile(filepath.Join(filepath.Dir(source), "config.schema.json"), []byte(`{"type":"object"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	artifactDirectory := filepath.Join(root, "target", "nre-ci", "waf")
	if err := os.MkdirAll(artifactDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(artifactDirectory, "waf")
	if err := os.WriteFile(artifact, []byte("native"), 0o755); err != nil {
		t.Fatal(err)
	}
	wasm := filepath.Join(artifactDirectory, "plugin.wasm")
	if err := os.WriteFile(wasm, []byte("wasm"), 0o644); err != nil {
		t.Fatal(err)
	}
	trust := testReleaseTrust(t)
	metadata, err := releaseManifest(source, "waf", pluginArtifactSpec{kind: artifactRPCService, packageName: "sakullla-waf", artifactName: "waf"}, artifact, &trust)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.entry != "artifacts/linux-amd64/waf" || metadata.artifactMode != "executable" {
		t.Fatalf("waf native artifact destination = %s mode=%s", metadata.entry, metadata.artifactMode)
	}
	if metadata.extraFiles["artifacts/waf.wasm"] != wasm {
		t.Fatalf("waf wasm extra file = %#v", metadata.extraFiles)
	}
	generated, err := pluginmanifest.Load(metadata.manifest)
	if err != nil {
		t.Fatal(err)
	}
	wasmDigest := sha256.Sum256([]byte("wasm"))
	for _, declared := range generated.Artifacts {
		if declared.Path == "artifacts/waf.wasm" {
			if got, want := declared.SHA256, hex.EncodeToString(wasmDigest[:]); got != want {
				t.Fatalf("generated WAF wasm digest = %s, want %s", got, want)
			}
			if got, want := declared.Size, int64(len("wasm")); got != want {
				t.Fatalf("generated WAF wasm size = %d, want %d", got, want)
			}
			return
		}
	}
	t.Fatal("generated manifest omitted artifacts/waf.wasm")
}

func writeRPCManifest(t *testing.T, root, pluginID, id, kind, abi, entry string) {
	t.Helper()
	directory := filepath.Join(root, "plugins", pluginID)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	document := map[string]any{
		"schema_version": 1, "id": id, "version": "0.1.0", "name": "Reverse L4", "description": "fixture",
		"compatibility": map[string]any{"host": "*", "agent": "*"}, "runtime": map[string]any{"kind": kind, "abi": abi, "host_scope": "agent", "entry": entry},
		"artifacts":        []map[string]any{{"path": "artifacts/linux-amd64/" + pluginID, "sha256": strings.Repeat("a", 64), "size": 1, "mode": "executable", "goos": "linux", "goarch": "amd64"}},
		"extension_points": []string{"l4.accept"}, "permissions": []map[string]string{{"name": "l4.inspect"}}, "config_schema": "config.schema.json",
		"resource_budget": map[string]any{"timeout_ms": 1000, "memory_bytes": 65536, "concurrency": 1, "input_bytes": 1, "output_bytes": 1, "cpu_millis": 1, "restarts": 0},
		"failure_policy":  map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "on-failure", "core_fallback": "preserve"},
		"signature":       map[string]any{"algorithm": "ed25519", "key_id": "sakullla-official-root-2026", "file": "signature.json"},
		"cleanup":         map[string]any{"instances": "delete", "config": "delete", "owned_data": "delete", "grants": "delete", "shared_refs": "retain", "audit_events": "retain"},
	}
	wire, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plugin.yaml"), wire, 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeWAFDualFaceManifest(t *testing.T, root string, mutate func(map[string]any)) {
	t.Helper()
	directory := filepath.Join(root, "plugins", "waf")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	document := map[string]any{
		"schema_version": 1, "id": "waf", "version": "0.1.0", "name": "Web 防火墙", "description": "fixture",
		"compatibility": map[string]any{"host": "*", "agent": "*"},
		"runtime": map[string]any{
			"kind": "rpc-service", "abi": "nre:rpc/v1", "host_scope": "control-plane", "entry": "waf", "policy_kind": "waf",
			"policy": map[string]any{
				"kind": "wasm-policy", "abi": "nre:policy/v1", "host_scope": "agent", "entry": "artifacts/waf.wasm",
				"resource_budget": map[string]any{"timeout_ms": 2, "memory_bytes": 16777216, "concurrency": 64, "input_bytes": 131072, "output_bytes": 4096},
				"failure_policy":  map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "never", "core_fallback": "preserve"},
			},
		},
		"artifacts": []map[string]any{
			{"path": "artifacts/linux-amd64/waf", "sha256": strings.Repeat("a", 64), "size": 1, "mode": "executable", "goos": "linux", "goarch": "amd64"},
			{"path": "artifacts/waf.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"},
		},
		"extension_points": []string{"ui.route", "http.request"},
		"permissions":      []map[string]string{{"name": "http.rule"}}, "config_schema": "config.schema.json",
		"resource_budget": map[string]any{"timeout_ms": 1000, "memory_bytes": 65536, "concurrency": 1, "input_bytes": 1, "output_bytes": 1, "cpu_millis": 1, "restarts": 0},
		"failure_policy":  map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "on-failure", "core_fallback": "preserve"},
		"signature":       map[string]any{"algorithm": "ed25519", "key_id": "sakullla-official-root-2026", "file": "signature.json"},
		"cleanup":         map[string]any{"instances": "delete", "config": "delete", "owned_data": "delete", "grants": "delete", "shared_refs": "retain", "audit_events": "retain"},
	}
	if mutate != nil {
		mutate(document)
	}
	wire, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plugin.yaml"), wire, 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeIPPolicyDualFaceManifest(t *testing.T, root string, mutate func(map[string]any)) {
	t.Helper()
	directory := filepath.Join(root, "plugins", "ip-policy")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	document := map[string]any{
		"schema_version": 1, "id": "ip-policy", "version": "0.2.0", "name": "IP 策略", "description": "fixture",
		"compatibility": map[string]any{"host": "*", "agent": "*"},
		"runtime": map[string]any{
			"kind": "rpc-service", "abi": "nre:rpc/v1", "host_scope": "control-plane", "entry": "ip-policy", "policy_kind": "ip",
			"policy": map[string]any{"kind": "wasm-policy", "abi": "nre:policy/v1", "host_scope": "agent", "entry": "artifacts/ip-policy.wasm", "resource_budget": map[string]any{"timeout_ms": 2, "memory_bytes": 16777216, "concurrency": 64, "input_bytes": 131072, "output_bytes": 4096}, "failure_policy": map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "never", "core_fallback": "preserve"}},
		},
		"artifacts":        []map[string]any{{"path": "artifacts/linux-amd64/ip-policy", "sha256": strings.Repeat("a", 64), "size": 1, "mode": "executable", "goos": "linux", "goarch": "amd64"}, {"path": "artifacts/ip-policy.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"}},
		"extension_points": []string{"ui.route", "http.request", "l4.accept"}, "ui_route_id": "ip-policy", "metadata": map[string]string{"policy.mode.handling": "raw-decision-v1"},
		"permissions": []map[string]string{{"name": "ui.dynamic"}}, "config_schema": "config.schema.json",
		"resource_budget": map[string]any{"timeout_ms": 1000, "memory_bytes": 65536, "concurrency": 1, "input_bytes": 1, "output_bytes": 1, "cpu_millis": 1, "restarts": 0},
		"failure_policy":  map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "on-failure", "core_fallback": "preserve"},
		"signature":       map[string]any{"algorithm": "ed25519", "key_id": "sakullla-official-root-2026", "file": "signature.json"}, "cleanup": map[string]any{"instances": "delete", "config": "delete", "owned_data": "delete", "grants": "delete", "shared_refs": "retain", "audit_events": "retain"},
	}
	if mutate != nil {
		mutate(document)
	}
	wire, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plugin.yaml"), wire, 0o600); err != nil {
		t.Fatal(err)
	}
}

func writeRateLimitDualFaceManifest(t *testing.T, root string, mutate func(map[string]any)) {
	t.Helper()
	directory := filepath.Join(root, "plugins", "rate-limit")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	document := map[string]any{
		"schema_version": 1, "id": "rate-limit", "version": "0.2.0", "name": "速率限制", "description": "fixture",
		"compatibility": map[string]any{"host": "*", "agent": "*"},
		"runtime": map[string]any{
			"kind": "rpc-service", "abi": "nre:rpc/v1", "host_scope": "control-plane", "entry": "rate-limit", "policy_kind": "rate",
			"policy": map[string]any{"kind": "wasm-policy", "abi": "nre:policy/v1", "host_scope": "agent", "entry": "artifacts/rate-limit.wasm", "resource_budget": map[string]any{"timeout_ms": 20, "memory_bytes": 16777216, "concurrency": 64, "input_bytes": 131072, "output_bytes": 4096}, "failure_policy": map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "never", "core_fallback": "preserve"}},
		},
		"artifacts":        []map[string]any{{"path": "artifacts/linux-amd64/rate-limit", "sha256": strings.Repeat("a", 64), "size": 1, "mode": "executable", "goos": "linux", "goarch": "amd64"}, {"path": "artifacts/rate-limit.wasm", "sha256": strings.Repeat("b", 64), "size": 1, "mode": "wasm"}},
		"extension_points": []string{"ui.route", "http.request", "l4.accept"}, "ui_route_id": "rate-limit",
		"permissions": []map[string]string{{"name": "ui.dynamic"}}, "config_schema": "config.schema.json",
		"resource_budget": map[string]any{"timeout_ms": 1000, "memory_bytes": 65536, "concurrency": 1, "input_bytes": 1, "output_bytes": 1, "cpu_millis": 1, "restarts": 0},
		"failure_policy":  map[string]any{"on_error": "fail-closed", "on_budget": "fail-closed", "restart": "on-failure", "core_fallback": "preserve"},
		"signature":       map[string]any{"algorithm": "ed25519", "key_id": "sakullla-official-root-2026", "file": "signature.json"},
		"cleanup":         map[string]any{"instances": "delete", "config": "delete", "owned_data": "delete", "grants": "delete", "shared_refs": "retain", "audit_events": "retain"},
	}
	if mutate != nil {
		mutate(document)
	}
	wire, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "plugin.yaml"), wire, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPerformanceReleaseRejectsSelfAttestedOrMissingEvidence(t *testing.T) {
	err := checkPerformance(context.Background(), []string{"--profile", "release"})
	if !errors.Is(err, performance.ErrReleaseCapabilities) {
		t.Fatalf("release profile did not fail at the trusted Agent capability gate: %v", err)
	}
	if err := checkPerformance(context.Background(), []string{"--profile", "release", "--evidence", "self-attested.json"}); err == nil {
		t.Fatal("performance command accepted caller-supplied release evidence")
	}
}
