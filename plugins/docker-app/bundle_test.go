package dockerapp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

func buildRawZip(t *testing.T, entries []struct {
	name    string
	mode    os.FileMode
	content []byte
}) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		hdr := &zip.FileHeader{
			Name:   e.name,
			Method: zip.Deflate,
		}
		if e.mode != 0 {
			hdr.SetMode(e.mode)
		}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExportAndImportAppBundleRedactedAndPlaintext(t *testing.T) {
	compose := "services:\n  db:\n    image: postgres:16\n    environment:\n      POSTGRES_PASSWORD: ${DB_PASSWORD:?missing}\n      TZ: ${TZ:-UTC}\n"
	app := App{
		ID:      "vault",
		AgentID: "agent-1",
		Compose: compose,
		Env:     "DB_PASSWORD=super-secret-password-999\nTZ=Asia/Shanghai\n",
	}
	meta := &AppMeta{
		AppID:       "vault",
		DisplayName: "Vault DB",
		Group:       "infra",
		Tags:        []string{"db", "prod"},
		Note:        "primary database",
		Icon:        "database",
		Pinned:      true,
	}

	// Default mode: includeEnvValues=false -> redacted skeleton with ZERO plaintext secrets.
	redactedZip, err := ExportAppBundle(app, meta, false, time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ExportAppBundle redacted err = %v", err)
	}
	if bytes.Contains(redactedZip, []byte("super-secret-password-999")) {
		t.Fatalf("redacted zip leaked secret bytes")
	}

	importedRedacted, err := ImportAppBundle(redactedZip)
	if err != nil {
		t.Fatalf("ImportAppBundle redacted err = %v", err)
	}
	if importedRedacted.AppID != "vault" || importedRedacted.Compose != compose {
		t.Fatalf("importedRedacted mismatch: %#v", importedRedacted)
	}
	if !importedRedacted.RedactedEnv {
		t.Fatalf("expected RedactedEnv=true")
	}
	if strings.Contains(importedRedacted.Env, "super-secret-password-999") || strings.Contains(importedRedacted.Env, "Asia/Shanghai") {
		t.Fatalf("redacted .env skeleton leaked values: %q", importedRedacted.Env)
	}
	if !strings.Contains(importedRedacted.Env, "DB_PASSWORD=\n") || !strings.Contains(importedRedacted.Env, "TZ=\n") {
		t.Fatalf("redacted .env skeleton missing keys: %q", importedRedacted.Env)
	}
	if importedRedacted.Meta == nil || importedRedacted.Meta.DisplayName != "Vault DB" || importedRedacted.Meta.Group != "infra" || !importedRedacted.Meta.Pinned {
		t.Fatalf("imported meta = %#v", importedRedacted.Meta)
	}
	if len(importedRedacted.Variables) != 2 {
		t.Fatalf("expected 2 analyzed variables, got %#v", importedRedacted.Variables)
	}

	// Explicit plaintext mode: includeEnvValues=true -> preserves original .env.
	plainZip, err := ExportAppBundle(app, meta, true, time.Date(2026, 12, 20, 5, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ExportAppBundle plaintext err = %v", err)
	}
	importedPlain, err := ImportAppBundle(plainZip)
	if err != nil {
		t.Fatalf("ImportAppBundle plaintext err = %v", err)
	}
	if importedPlain.RedactedEnv {
		t.Fatalf("expected RedactedEnv=false for explicit plaintext bundle")
	}
	if importedPlain.Env != app.Env {
		t.Fatalf("plaintext env = %q want %q", importedPlain.Env, app.Env)
	}
}

func TestImportAppBundleSecurityGuards(t *testing.T) {
	validCompose := []byte("services:\n  web:\n    image: nginx:1.27\n")

	t.Run("zip slip parent traversal rejected", func(t *testing.T) {
		raw := buildRawZip(t, []struct {
			name    string
			mode    os.FileMode
			content []byte
		}{
			{name: "compose.yaml", mode: 0o644, content: validCompose},
			{name: "../evil.txt", mode: 0o644, content: []byte("pwn")},
		})
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleUnsafeEntry) {
			t.Fatalf("err = %v, want ErrBundleUnsafeEntry", err)
		}
	})

	t.Run("absolute path and backslash rejected", func(t *testing.T) {
		for _, badName := range []string{"/etc/passwd", `..\..\evil.yaml`, "C:evil.yaml", "./compose.yaml"} {
			raw := buildRawZip(t, []struct {
				name    string
				mode    os.FileMode
				content []byte
			}{{name: badName, mode: 0o644, content: validCompose}})
			if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleUnsafeEntry) {
				t.Fatalf("name=%q err=%v want ErrBundleUnsafeEntry", badName, err)
			}
		}
	})

	t.Run("symlink entry rejected", func(t *testing.T) {
		raw := buildRawZip(t, []struct {
			name    string
			mode    os.FileMode
			content []byte
		}{
			{name: "compose.yaml", mode: 0o644, content: validCompose},
			{name: ".env", mode: os.ModeSymlink | 0o777, content: []byte("/etc/shadow")},
		})
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleUnsafeEntry) {
			t.Fatalf("symlink err = %v, want ErrBundleUnsafeEntry", err)
		}
	})

	t.Run("directory entry rejected", func(t *testing.T) {
		raw := buildRawZip(t, []struct {
			name    string
			mode    os.FileMode
			content []byte
		}{
			{name: "subdir/", mode: os.ModeDir | 0o755, content: nil},
			{name: "compose.yaml", mode: 0o644, content: validCompose},
		})
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleUnsafeEntry) {
			t.Fatalf("dir err = %v, want ErrBundleUnsafeEntry", err)
		}
	})

	t.Run("too many entries rejected", func(t *testing.T) {
		entries := make([]struct {
			name    string
			mode    os.FileMode
			content []byte
		}, MaxBundleEntries+1)
		entries[0] = struct {
			name    string
			mode    os.FileMode
			content []byte
		}{name: "compose.yaml", mode: 0o644, content: validCompose}
		for i := 1; i < len(entries); i++ {
			entries[i] = struct {
				name    string
				mode    os.FileMode
				content []byte
			}{name: "f" + string(rune('a'+i)) + ".txt", mode: 0o644, content: []byte("ok")}
		}
		raw := buildRawZip(t, entries)
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleTooManyEntries) {
			t.Fatalf("too many entries err = %v, want ErrBundleTooManyEntries", err)
		}
	})

	t.Run("zip bomb exceeding 2MiB uncompressed rejected", func(t *testing.T) {
		huge := bytes.Repeat([]byte("A"), MaxBundleUncompressedBytes+4096)
		raw := buildRawZip(t, []struct {
			name    string
			mode    os.FileMode
			content []byte
		}{
			{name: "compose.yaml", mode: 0o644, content: validCompose},
			{name: "bomb.txt", mode: 0o644, content: huge},
		})
		// Compressed payload is tiny (<10KiB), proving decompression budget enforcement.
		if len(raw) >= MaxBundleZipBytes {
			t.Fatalf("expected highly compressed bomb, got %d bytes", len(raw))
		}
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleTooLarge) {
			t.Fatalf("zip bomb err = %v, want ErrBundleTooLarge", err)
		}
	})

	t.Run("non-utf8 content rejected", func(t *testing.T) {
		raw := buildRawZip(t, []struct {
			name    string
			mode    os.FileMode
			content []byte
		}{
			{name: "compose.yaml", mode: 0o644, content: validCompose},
			{name: ".env", mode: 0o644, content: []byte{0xff, 0xfe, 0x00, 0x01}},
		})
		if _, err := ImportAppBundle(raw); !errors.Is(err, ErrBundleInvalidUTF8) {
			t.Fatalf("non-utf8 err = %v, want ErrBundleInvalidUTF8", err)
		}
	})
}

func TestBundleHTTPEndpointsWithoutS3(t *testing.T) {
	catalog := NewReportedEngineCatalog()
	// Intentionally offline node & NO S3 repository: export/import must still work!
	catalog.Replace(AgentEngineReport{AgentID: "agent-1", Online: false, Installed: false})
	controller, err := NewController(ControllerConfig{
		PackageDigest: "pkg", ArtifactDigest: "art",
		Admission: TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
			return PreparedAdmissionFuncs{}, nil
		}),
		UIEngineSource: catalog,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "pkg", ArtifactDigest: "art",
		GrantedScopes: []string{"http.rule", "ui.dynamic", "service.revocable-resource-handle", "storage.read", "storage.write", "runtime.identity", "secret.scoped.read", "secret.scoped.write"},
		Generation:    "gen-1",
	}); err != nil {
		t.Fatal(err)
	}
	initCfg := `{"apps":[{"id":"blog","agent_id":"agent-1","generation":"gen-1","compose":"services:\n  web:\n    image: ghost:5\n    environment:\n      API_KEY: ${API_KEY:?required}\n","env":"API_KEY=secret-blog-key\n"}]}`
	if resp := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1", Config: []byte(initCfg)}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	if resp := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil {
		t.Fatal(resp.Error)
	}
	defer func() { _ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}) }()

	// Export redacted bundle (default).
	exportRec := httptest.NewRecorder()
	controller.ServeHTTP(exportRec, migrateHTTPRequest(http.MethodPost, "/api/apps/blog/bundle/export", `{}`))
	if exportRec.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", exportRec.Code, exportRec.Body.String())
	}
	if ct := exportRec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if bytes.Contains(exportRec.Body.Bytes(), []byte("secret-blog-key")) {
		t.Fatalf("exported default bundle leaked plaintext secret")
	}

	// Import bundle back through /api/compose/bundle/import.
	importPayload, _ := json.Marshal(map[string]any{
		"filename": "blog-bundle.zip",
		"data":     base64.StdEncoding.EncodeToString(exportRec.Body.Bytes()),
	})
	importRec := httptest.NewRecorder()
	controller.ServeHTTP(importRec, migrateHTTPRequest(http.MethodPost, "/api/compose/bundle/import", string(importPayload)))
	if importRec.Code != http.StatusOK {
		t.Fatalf("import status=%d body=%s", importRec.Code, importRec.Body.String())
	}
	var resp appAPIResponse
	if err := json.Unmarshal(importRec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ImportedBundle == nil || resp.ImportedBundle.AppID != "blog" || !resp.ImportedBundle.RedactedEnv {
		t.Fatalf("unexpected imported bundle = %#v", resp.ImportedBundle)
	}

	// Zip Slip rejected with HTTP 400.
	badZip := buildRawZip(t, []struct {
		name    string
		mode    os.FileMode
		content []byte
	}{{name: "../escape.yaml", mode: 0o644, content: []byte("services:\n  a:\n    image: busybox\n")}})
	badPayload, _ := json.Marshal(map[string]any{"data": base64.StdEncoding.EncodeToString(badZip)})
	badRec := httptest.NewRecorder()
	controller.ServeHTTP(badRec, migrateHTTPRequest(http.MethodPost, "/api/compose/bundle/import", string(badPayload)))
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for zip slip, got %d body=%s", badRec.Code, badRec.Body.String())
	}
}
