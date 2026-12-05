package shadowsocksserver

import (
	"context"
	"encoding/json"
	"testing"
	"testing/synctest"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type delayedListenHost struct{ uiListenHost }

func (h *delayedListenHost) Call(ctx context.Context, call pluginsdk.HostRuntimeCall, target any) error {
	if decodePluginCallRequestFromCall(call).Name == pluginCallListenReport {
		select {
		case <-time.After(2 * time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return h.uiListenHost.Call(ctx, call, target)
}

func TestActivateRestoresPersistedListensWithoutPanelView(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		host := &delayedListenHost{uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}}
		state := &uiMemoryListenState{found: true, listens: []ListenRule{{
			ID: "listen-1", AgentID: "agent-1", Port: 43816, Method: "aes-256-gcm",
			Users: []User{{ID: "user-1", SecretRef: "user-secret", SecretVersion: "v1", Enabled: true}},
		}}}
		start := time.Now()
		startManagedListenController(t, host, state)
		if elapsed := time.Since(start); elapsed != 0 {
			t.Fatalf("activation waited %v for Agent reconciliation", elapsed)
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		host.mu.Lock()
		defer host.mu.Unlock()
		if len(host.apply) != 1 || len(host.apply[0].Listens) != 1 || host.apply[0].Listens[0].Port != 43816 {
			t.Fatalf("initial apply = %+v", host.apply)
		}
	})
}

func TestReconcilerReappliesAfterAgentDropsListens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		host := &uiListenHost{online: true, node: NodeAddresses{DDNS: "ss.example.com"}}
		state := &uiMemoryListenState{found: true, listens: []ListenRule{{
			ID: "listen-1", AgentID: "agent-1", Port: 43816, Method: "aes-256-gcm",
			Users: []User{{ID: "user-1", SecretRef: "user-secret", SecretVersion: "v1", Enabled: true}},
		}}}
		controller := startManagedListenController(t, host, state)
		synctest.Wait()

		host.mu.Lock()
		host.live = nil
		host.apply = nil
		host.mu.Unlock()

		time.Sleep(listenReconcileInterval)
		synctest.Wait()
		host.mu.Lock()
		applied := len(host.apply)
		host.mu.Unlock()
		if applied != 1 {
			t.Fatalf("reconciler apply count = %d, want 1", applied)
		}

		if result := controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-a"}); result.Error != nil {
			t.Fatal(result.Error)
		}
		host.mu.Lock()
		host.live = nil
		stopped := len(host.apply)
		host.mu.Unlock()
		time.Sleep(2 * listenReconcileInterval)
		synctest.Wait()
		host.mu.Lock()
		defer host.mu.Unlock()
		if len(host.apply) != stopped {
			t.Fatalf("reconciler kept applying after stop: %d -> %d", stopped, len(host.apply))
		}
	})
}

func startManagedListenController(t *testing.T, host hostRuntimeCaller, state ListenCatalogStore) *Controller {
	t.Helper()
	managed := newHostCapabilityRuntime(&managedRuntimeFake{})
	controller, err := NewController(ControllerConfig{
		PackageDigest: "package", ArtifactDigest: "artifact", InstanceID: "instance-a",
		ManagedRuntime: managed, ListenRuntime: newHostCapabilityRuntime(host), ListenState: state,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = controller.Handshake(context.Background(), pluginsdk.RPCHandshakeRequest{
		ABI: pluginsdk.RPCABIV1, PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: "package", ArtifactDigest: "artifact", GrantedScopes: requiredGrants(),
		Generation: "generation-a", RequiredFeatures: supportedFeatures(),
	}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(Configuration{Generation: "provider"})
	if err != nil {
		t.Fatal(err)
	}
	if result := controller.Prepare(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-a", Config: wire}); result.Error != nil {
		t.Fatal(result.Error)
	}
	if result := controller.Activate(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-a"}); result.Error != nil {
		t.Fatal(result.Error)
	}
	t.Cleanup(func() {
		_ = controller.Stop(context.Background(), pluginsdk.LifecycleRequest{Generation: "generation-a"})
	})
	return controller
}
