package ratelimit

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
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
