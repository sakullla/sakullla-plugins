package dockerapp

import (
	"context"
	"errors"
	"testing"
)

func TestDeployComposeAppForAgentBindsAgentBeforeApplyAndRejectsForeignID(t *testing.T) {
	t.Parallel()
	auditor := AuditorFunc(func(AuditRecord) {})
	var applied App
	executor := AppApplyExecutorFunc(func(_ context.Context, app App) error {
		applied = app
		return nil
	})
	report := AgentEngineReport{AgentID: "agent-1", Online: true, Installed: true, Version: "27.1.1"}
	compose := "services:\n  web:\n    image: nginx:1.27\n    environment:\n      APP_MODE: production\n      FEATURE_FLAG: enabled\n"
	environment := "DATABASE_PASSWORD=fixture-value\n"
	spec := ComposeDeploySpec{AppID: "media", Generation: "generation-1", Compose: compose, Env: environment}

	apps, err := DeployComposeAppForAgent(context.Background(), nil, spec, report, executor, auditor)
	if err != nil {
		t.Fatal(err)
	}
	if applied.ID != "media" || applied.AgentID != "agent-1" || applied.Compose != compose || applied.Env != environment {
		t.Fatalf("apply saw %#v", applied)
	}
	if len(apps) != 1 || apps[0].ID != "media" || apps[0].AgentID != "agent-1" || apps[0].Compose != compose || apps[0].Env != environment {
		t.Fatalf("upserted apps=%#v", apps)
	}

	applied = App{}
	other := AgentEngineReport{AgentID: "agent-2", Online: true, Installed: true, Version: "27.1.1"}
	next, err := DeployComposeAppForAgent(context.Background(), apps, spec, other, executor, auditor)
	if !errors.Is(err, ErrAppAgentConflict) {
		t.Fatalf("foreign deploy err=%v", err)
	}
	if applied.ID != "" {
		t.Fatalf("foreign deploy applied %#v", applied)
	}
	if len(next) != 1 || next[0].ID != "media" || next[0].AgentID != "agent-1" {
		t.Fatalf("foreign deploy mutated apps=%#v", next)
	}

	spec.Generation = "generation-2"
	applied = App{}
	next, err = DeployComposeAppForAgent(context.Background(), apps, spec, report, executor, auditor)
	if err != nil || applied.AgentID != "agent-1" || len(next) != 1 || next[0].AgentID != "agent-1" || next[0].Generation != "generation-2" {
		t.Fatalf("same-agent update apps=%#v applied=%#v err=%v", next, applied, err)
	}
}

func TestDeployComposeAppRequiresHighRiskConfirmation(t *testing.T) {
	t.Parallel()
	auditor := AuditorFunc(func(AuditRecord) {})
	var applied []App
	executor := AppApplyExecutorFunc(func(_ context.Context, app App) error {
		applied = append(applied, app)
		return nil
	})
	engine := EngineObservation{Installed: true, Version: "27.1.1"}
	original := []App{{ID: "kept", Image: "nginx:keep", Generation: "generation-0", Compose: "services:\n  keep:\n    image: nginx:keep\n"}}
	highRisk := "services:\n  web:\n    image: nginx:latest\n    privileged: true\n    cap_add:\n      - NET_ADMIN\n    volumes:\n      - /host:/data\n"
	spec := ComposeDeploySpec{AppID: "media", Generation: "generation-1", Compose: highRisk}

	apps, err := DeployComposeApp(context.Background(), original, spec, engine, executor, auditor)
	if !errors.Is(err, ErrInvalidPreview) || len(applied) != 0 || len(apps) != 1 || apps[0].ID != "kept" {
		t.Fatalf("unconfirmed high-risk deploy apps=%#v applied=%#v err=%v", apps, applied, err)
	}

	preview, err := PreviewComposeDocument(spec.AppID, spec.Generation, spec.Compose, "")
	if err != nil || !RequiresRiskConfirmation(preview) || preview.Digest == "" {
		t.Fatalf("high-risk preview=%#v err=%v", preview, err)
	}
	kinds := map[RiskKind]bool{}
	for _, item := range preview.Items {
		kinds[item.Kind] = true
	}
	if !kinds[RiskPrivileged] || !kinds[RiskHostMount] || !kinds[RiskCapability] {
		t.Fatalf("preview missing blocking risks: %#v", preview.Items)
	}

	spec.Confirm = "not-the-digest"
	apps, err = DeployComposeApp(context.Background(), original, spec, engine, executor, auditor)
	if !errors.Is(err, ErrInvalidPreview) || len(applied) != 0 || len(apps) != 1 || apps[0].ID != "kept" {
		t.Fatalf("mismatched digest deploy apps=%#v applied=%#v err=%v", apps, applied, err)
	}

	spec.Confirm = preview.Digest
	apps, err = DeployComposeApp(context.Background(), original, spec, engine, executor, auditor)
	if err != nil || len(applied) != 1 || len(apps) != 2 {
		t.Fatalf("confirmed high-risk deploy apps=%#v applied=%#v err=%v", apps, applied, err)
	}

	networkOnly := ComposeDeploySpec{AppID: "front", Generation: "generation-1", Compose: "services:\n  web:\n    image: nginx:latest\n    networks: [front]\n"}
	networkPreview, err := PreviewComposeDocument(networkOnly.AppID, networkOnly.Generation, networkOnly.Compose, "")
	if err != nil || RequiresRiskConfirmation(networkPreview) {
		t.Fatalf("network-only preview required confirm: %#v err=%v", networkPreview, err)
	}
	apps, err = DeployComposeApp(context.Background(), original, networkOnly, engine, executor, auditor)
	if err != nil || len(apps) != 2 {
		t.Fatalf("network-only deploy apps=%#v err=%v", apps, err)
	}
}

type testLogSnapshotReader struct {
	seen     []string
	snapshot LogSnapshot
}

func (reader *testLogSnapshotReader) ReadLogs(ctx context.Context, app App, service string) (string, error) {
	snapshot, err := reader.ReadLogsSnapshot(ctx, app, service)
	return snapshot.Logs, err
}

func (reader *testLogSnapshotReader) ReadLogsSnapshot(_ context.Context, _ App, service string) (LogSnapshot, error) {
	reader.seen = append(reader.seen, service)
	return reader.snapshot, nil
}

func TestReadAppLogsAllServicesAndReadServiceLogsContract(t *testing.T) {
	t.Parallel()
	auditor := AuditorFunc(func(AuditRecord) {})
	app := App{
		ID:      "stack",
		Compose: "services:\n  web:\n    image: nginx:1.27\n  db:\n    image: postgres:16\n",
	}
	reader := &testLogSnapshotReader{
		snapshot: LogSnapshot{Logs: "web-1 | hi\ndb-1 | ok\n", Truncated: true},
	}

	// ReadAppLogs supports both "" and "__all__" for merged stack logs.
	for _, target := range []string{"", AllServicesLogTarget} {
		snapshot, err := ReadAppLogs(context.Background(), app, target, reader, auditor)
		if err != nil || !snapshot.Truncated || snapshot.Logs != reader.snapshot.Logs {
			t.Fatalf("ReadAppLogs(%q) = %+v err=%v", target, snapshot, err)
		}
	}
	if len(reader.seen) != 2 || reader.seen[0] != "" || reader.seen[1] != "" {
		t.Fatalf("expected empty service forwarded for all-services reads, got %q", reader.seen)
	}

	// ReadAppLogs still rejects unknown services.
	if _, err := ReadAppLogs(context.Background(), app, "missing", reader, auditor); !errors.Is(err, ErrUnknownService) {
		t.Fatalf("ReadAppLogs unknown service err=%v", err)
	}

	// ReadServiceLogs strictly rejects empty and unknown service names.
	for _, bad := range []string{"", AllServicesLogTarget, "missing"} {
		if _, err := ReadServiceLogs(context.Background(), app, bad, reader, auditor); !errors.Is(err, ErrUnknownService) {
			t.Fatalf("ReadServiceLogs(%q) err=%v want ErrUnknownService", bad, err)
		}
	}
}
