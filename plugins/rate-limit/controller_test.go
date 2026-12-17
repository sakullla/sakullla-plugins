package ratelimit

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type memoryConfigStore struct {
	stored []Configuration
	err    error
}

func (store *memoryConfigStore) StoreConfig(_ context.Context, cfg Configuration) error {
	if store.err != nil {
		return store.err
	}
	store.stored = append(store.stored, cfg)
	return nil
}

func startReadyController(t *testing.T, cfg ControllerConfig) *Controller {
	t.Helper()
	if cfg.PackageDigest == "" {
		cfg.PackageDigest = "pkg-digest"
	}
	if cfg.ArtifactDigest == "" {
		cfg.ArtifactDigest = "art-digest"
	}
	controller, err := NewController(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := controller.Handshake(ctx, pluginsdk.RPCHandshakeRequest{
		ABI:            pluginsdk.RPCABIV1,
		PluginID:       PluginID,
		PluginVersion:  PluginVersion,
		PackageDigest:  cfg.PackageDigest,
		ArtifactDigest: cfg.ArtifactDigest,
		Generation:     "gen-1",
		GrantedScopes:  requiredGrants(),
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(DefaultConfiguration())
	if err != nil {
		t.Fatal(err)
	}
	if resp := controller.Prepare(ctx, pluginsdk.LifecycleRequest{
		Generation: "gen-1",
		Config:     raw,
	}); resp.Error != nil || resp.Success == nil || !resp.Success.Ready {
		t.Fatalf("Prepare() = %+v", resp)
	}
	if resp := controller.Activate(ctx, pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil || resp.Success == nil || !resp.Success.Ready {
		t.Fatalf("Activate() = %+v", resp)
	}
	return controller
}

func TestControllerLifecycleAndRevocation(t *testing.T) {
	store := &memoryConfigStore{}
	controller := startReadyController(t, ControllerConfig{Configs: store})

	if !controller.uiReady() {
		t.Fatal("controller should be ready after Prepare/Activate")
	}

	next := DefaultConfiguration()
	next.MaxKeys = 2048
	next.HTTP.Global.Enabled = true
	if err := controller.replaceConfig(context.Background(), next); err != nil {
		t.Fatalf("replaceConfig() error = %v", err)
	}
	if got := controller.currentConfig(); got != next {
		t.Fatalf("currentConfig() = %+v, want %+v", got, next)
	}
	if len(store.stored) != 1 || store.stored[0] != next {
		t.Fatalf("stored configs = %+v", store.stored)
	}

	defaults, err := controller.resetConfig(context.Background())
	if err != nil {
		t.Fatalf("resetConfig() error = %v", err)
	}
	if defaults != DefaultConfiguration() || controller.currentConfig() != defaults {
		t.Fatalf("resetConfig() did not restore defaults: %+v", defaults)
	}

	if resp := controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "gen-1"}); resp.Error != nil || resp.Success == nil || !resp.Success.Ready {
		t.Fatalf("Stop() = %+v", resp)
	}
	if controller.uiReady() {
		t.Fatal("controller must not report uiReady after Stop")
	}
}

func TestControllerReplaceConfigFailsClosedWhenStoreUnavailable(t *testing.T) {
	controller := startReadyController(t, ControllerConfig{})
	next := DefaultConfiguration()
	next.MaxKeys = 1024
	if err := controller.replaceConfig(context.Background(), next); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("replaceConfig() without store error = %v, want ErrUnavailable", err)
	}
	if controller.currentConfig().MaxKeys != DefaultMaxKeys {
		t.Fatal("failed replaceConfig mutated in-memory config")
	}
}
