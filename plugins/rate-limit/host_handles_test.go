package ratelimit

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"gopkg.in/yaml.v3"
)

type fakeHostRuntimeClient struct {
	lastCall       pluginsdk.HostRuntimeCall
	callResp       json.RawMessage
	callErr        error
	lastPolicyReq  pluginsdk.PolicyControlRequest
	policyResp     pluginsdk.PolicyControlResponse
	policyErr      error
	policyRespFunc func(pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error)
}

func (fake *fakeHostRuntimeClient) Call(_ context.Context, call pluginsdk.HostRuntimeCall, result any) error {
	fake.lastCall = call
	if fake.callErr != nil {
		return fake.callErr
	}
	if result != nil && len(fake.callResp) != 0 {
		return json.Unmarshal(fake.callResp, result)
	}
	return nil
}

func (fake *fakeHostRuntimeClient) ControlPolicy(_ context.Context, req pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error) {
	fake.lastPolicyReq = req
	if fake.policyRespFunc != nil {
		return fake.policyRespFunc(req)
	}
	return fake.policyResp, fake.policyErr
}

func TestHostCapabilityRuntimeStoreConfig(t *testing.T) {
	client := &fakeHostRuntimeClient{
		callResp: json.RawMessage(`{"stored":true}`),
	}
	runtime := newHostCapabilityRuntime(client)
	cfg := DefaultConfiguration()
	cfg.MaxKeys = 2048

	if err := runtime.StoreConfig(context.Background(), cfg); err != nil {
		t.Fatalf("StoreConfig() error = %v", err)
	}
	if client.lastCall.Operation != hostInstanceConfigOp {
		t.Fatalf("operation = %q, want %q", client.lastCall.Operation, hostInstanceConfigOp)
	}
	if !strings.HasPrefix(client.lastCall.OperationID, "rate-limit.config.") {
		t.Fatalf("unexpected operation_id = %q", client.lastCall.OperationID)
	}

	client.callResp = json.RawMessage(`{"stored":false}`)
	if err := runtime.StoreConfig(context.Background(), cfg); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("stored=false error = %v, want ErrUnavailable", err)
	}

	client.callErr = &pluginsdk.RuntimeError{Code: pluginsdk.ErrorPermissionDenied, Message: "denied"}
	if err := runtime.StoreConfig(context.Background(), cfg); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("permission denied error = %v, want ErrUnauthorized", err)
	}
}

func TestHostCapabilityRuntimeListEvents(t *testing.T) {
	client := &fakeHostRuntimeClient{
		callResp: json.RawMessage(`{"events":[{"code":"rate_limit.denied","action":"deny","path":"/api/login","agent_id":"node-1"}]}`),
	}
	runtime := newHostCapabilityRuntime(client)
	events, err := runtime.ListEvents(context.Background(), EventFilter{AgentID: "node-1", Limit: 20})
	if err != nil {
		t.Fatalf("ListEvents() error = %v", err)
	}
	if len(events) != 1 || events[0].Path != "/api/login" {
		t.Fatalf("unexpected events: %+v", events)
	}
	if client.lastCall.Operation != hostEventListOp {
		t.Fatalf("operation = %q, want %q", client.lastCall.Operation, hostEventListOp)
	}
	if _, err := runtime.ListEvents(context.Background(), EventFilter{AgentID: ""}); !errors.Is(err, ErrAgentRequired) {
		t.Fatalf("empty agent_id error = %v, want ErrAgentRequired", err)
	}
}

func TestHostCapabilityRuntimePolicyControl(t *testing.T) {
	mode := pluginsdk.PolicyModeObserve
	snapshot := pluginsdk.PolicySettingsSnapshot{
		Version: pluginsdk.PolicySettingsVersion{Revision: 1, InstanceVersion: 1},
		Settings: pluginsdk.PolicyModeSettings{
			Handling:    pluginsdk.PolicyModeHandlingRaw,
			DefaultMode: &mode,
		},
	}
	responseStage := pluginsdk.PolicyStageIdentity{Kind: pluginsdk.PolicyOverlayStageRate, PolicyID: "inst-rate-1"}
	client := &fakeHostRuntimeClient{
		policyRespFunc: func(req pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error) {
			if req.Action == pluginsdk.PolicyControlInspect {
				return pluginsdk.PolicyControlResponse{
					InstanceID: "inst-rate-1",
					Stage:      responseStage,
					Desired:    snapshot,
				}, nil
			}
			return pluginsdk.PolicyControlResponse{
				InstanceID: "inst-rate-1",
				Stage:      responseStage,
				Desired:    snapshot,
				Entries: []pluginsdk.PolicyEntrySnapshot{
					{
						Entry: pluginsdk.PolicyEntryTarget{
							NodeID: "node-1",
							Kind:   pluginsdk.PolicyEntryHTTP,
							ID:     "http-1",
							Token:  "entry-token-000000000001",
						},
						Desired: snapshot,
					},
				},
			}, nil
		},
	}
	runtime := newHostCapabilityRuntime(client)

	inspected, err := runtime.InspectPolicy(context.Background())
	if err != nil {
		t.Fatalf("InspectPolicy() error = %v", err)
	}
	if inspected.InstanceID != "inst-rate-1" || inspected.Stage.Kind != pluginsdk.PolicyOverlayStageRate {
		t.Fatalf("unexpected inspect response: %+v", inspected)
	}

	entries, err := runtime.ListEntries(context.Background())
	if err != nil {
		t.Fatalf("ListEntries() error = %v", err)
	}
	if len(entries) != 1 || entries[0].Entry.ID != "http-1" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
}

func TestHostCapabilityRuntimeStoreConfigOperationIDs(t *testing.T) {
	client := &fakeHostRuntimeClient{
		callResp: json.RawMessage(`{"stored":true}`),
	}
	runtime := newHostCapabilityRuntime(client)

	cfgA := DefaultConfiguration()
	cfgB := DefaultConfiguration()
	cfgB.MaxKeys = 8192

	// Without X-NRE-Operation-Key, an A -> B -> A sequence must emit distinct OperationIDs
	// so reverting config or repeating resets is never shadowed by the durable 30-day cache.
	if err := runtime.StoreConfig(context.Background(), cfgA); err != nil {
		t.Fatalf("StoreConfig(A1) error = %v", err)
	}
	opA1 := client.lastCall.OperationID
	if err := client.lastCall.Validate(); err != nil {
		t.Fatalf("StoreConfig(A1) call invalid: %v", err)
	}

	if err := runtime.StoreConfig(context.Background(), cfgB); err != nil {
		t.Fatalf("StoreConfig(B) error = %v", err)
	}
	opB := client.lastCall.OperationID
	if err := client.lastCall.Validate(); err != nil {
		t.Fatalf("StoreConfig(B) call invalid: %v", err)
	}

	if err := runtime.StoreConfig(context.Background(), cfgA); err != nil {
		t.Fatalf("StoreConfig(A2) error = %v", err)
	}
	opA2 := client.lastCall.OperationID
	if err := client.lastCall.Validate(); err != nil {
		t.Fatalf("StoreConfig(A2) call invalid: %v", err)
	}

	if opA1 == "" || opB == "" || opA2 == "" || opA1 == opB || opB == opA2 || opA1 == opA2 {
		t.Fatalf("expected distinct OperationIDs for A->B->A, got A1=%q B=%q A2=%q", opA1, opB, opA2)
	}

	// With X-NRE-Operation-Key, legitimate HTTP retries produce the same deterministic OperationID.
	retryCtx := withOperationKey(context.Background(), "operation/retry-key-42")
	if err := runtime.StoreConfig(retryCtx, cfgA); err != nil {
		t.Fatalf("StoreConfig(retry1) error = %v", err)
	}
	retryOp1 := client.lastCall.OperationID
	if err := client.lastCall.Validate(); err != nil {
		t.Fatalf("StoreConfig(retry1) call invalid: %v", err)
	}

	if err := runtime.StoreConfig(retryCtx, cfgA); err != nil {
		t.Fatalf("StoreConfig(retry2) error = %v", err)
	}
	retryOp2 := client.lastCall.OperationID
	if retryOp1 == "" || retryOp1 != retryOp2 {
		t.Fatalf("expected identical OperationID for same operation key, got %q vs %q", retryOp1, retryOp2)
	}

	otherCtx := withOperationKey(context.Background(), "operation/retry-key-43")
	if err := runtime.StoreConfig(otherCtx, cfgA); err != nil {
		t.Fatalf("StoreConfig(other) error = %v", err)
	}
	if client.lastCall.OperationID == retryOp1 {
		t.Fatalf("distinct operation keys collided on OperationID %q", retryOp1)
	}
}

func TestManifestPermissionsSatisfyPolicyControlAuthority(t *testing.T) {
	raw, err := os.ReadFile("plugin.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var manifest pluginsdk.Manifest
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	grants := make([]string, 0, len(manifest.Permissions))
	for _, perm := range manifest.Permissions {
		grants = append(grants, perm.Name)
	}

	mode := pluginsdk.PolicyModeObserve
	stage := pluginsdk.PolicyStageIdentity{Kind: pluginsdk.PolicyOverlayStageRate, PolicyID: "inst-rate-1"}
	authority := pluginsdk.PolicyControlAuthority{
		CallerInstanceID:      "inst-rate-1",
		CallerPluginID:        PluginID,
		CallerGeneration:      "gen-1",
		CallerResourceGroupID: "rg-rate-1",
		CallerLive:            true,
		InstanceID:            "inst-rate-1",
		PluginID:              PluginID,
		ResourceGroupID:       "rg-rate-1",
		Stage:                 stage,
		Entries: []pluginsdk.PolicyEntryTarget{
			{NodeID: "node-1", Kind: pluginsdk.PolicyEntryHTTP, ID: "http-1", Token: "entry-token-000000000001"},
		},
		InstanceVersion:  1,
		SettingsRevision: 1,
		Handling:         pluginsdk.PolicyModeHandlingRaw,
		DefaultMode:      &mode,
		Grants:           grants,
	}

	inspectReq := pluginsdk.PolicyControlRequest{Action: pluginsdk.PolicyControlInspect, Stage: rateStage}
	if err := pluginsdk.ValidatePolicyControlAuthority(inspectReq, authority); err != nil {
		t.Fatalf("manifest grants failed PolicyControlInspect authority: %v", err)
	}

	listReq := pluginsdk.PolicyControlRequest{Action: pluginsdk.PolicyControlListEntries, Stage: rateStage}
	if err := pluginsdk.ValidatePolicyControlAuthority(listReq, authority); err != nil {
		t.Fatalf("manifest grants failed PolicyControlListEntries authority: %v", err)
	}

	// Guard against regression: removing policy.entry-overlays must fail ListEntries authority.
	withoutOverlays := make([]string, 0, len(grants))
	for _, g := range grants {
		if g != string(pluginsdk.CapabilityPolicyEntryOverlays) {
			withoutOverlays = append(withoutOverlays, g)
		}
	}
	authorityWithoutOverlays := authority
	authorityWithoutOverlays.Grants = withoutOverlays
	if err := pluginsdk.ValidatePolicyControlAuthority(listReq, authorityWithoutOverlays); err == nil {
		t.Fatal("expected ValidatePolicyControlAuthority to reject ListEntries without policy.entry-overlays")
	}
}
