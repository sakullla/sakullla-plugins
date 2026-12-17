package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	hostInstanceConfigOp = pluginsdk.HostRuntimeInstanceConfig
	hostEventListOp      = pluginsdk.HostRuntimeEventList
)

var rateStage = pluginsdk.PolicyStageIdentity{Kind: pluginsdk.PolicyOverlayStageRate}

type hostRuntimeClient interface {
	Call(context.Context, pluginsdk.HostRuntimeCall, any) error
	ControlPolicy(context.Context, pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error)
}

type hostCapabilityRuntime struct {
	client hostRuntimeClient
}

func newHostCapabilityRuntime(client hostRuntimeClient) *hostCapabilityRuntime {
	if client == nil {
		return nil
	}
	return &hostCapabilityRuntime{client: client}
}

func (runtime *hostCapabilityRuntime) StoreConfig(ctx context.Context, config Configuration) error {
	if runtime == nil || runtime.client == nil {
		return ErrUnavailable
	}
	if err := config.Validate(); err != nil {
		return err
	}
	encoded, err := json.Marshal(config)
	if err != nil {
		return ErrUnavailable
	}
	request := pluginsdk.InstanceConfigRequest{Config: encoded}
	if err := request.Validate(); err != nil {
		return ErrUnavailable
	}
	var response pluginsdk.InstanceConfigResponse
	if err := callHost(ctx, runtime.client, configOperationID(encoded), hostInstanceConfigOp, request, &response); err != nil {
		return err
	}
	if !response.Stored {
		return ErrUnavailable
	}
	return nil
}

func (runtime *hostCapabilityRuntime) ListEvents(ctx context.Context, filter EventFilter) ([]pluginsdk.PolicyEvent, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrUnavailable
	}
	agentID := strings.TrimSpace(filter.AgentID)
	if !validAgentID(agentID) {
		return nil, ErrAgentRequired
	}
	request := pluginsdk.EventListRequest{
		AgentID:     agentID,
		Path:        strings.TrimSpace(filter.Path),
		Disposition: strings.TrimSpace(filter.Disposition),
		Since:       strings.TrimSpace(filter.Since),
		Until:       strings.TrimSpace(filter.Until),
		Limit:       filter.Limit,
	}
	if err := request.Validate(); err != nil {
		return nil, ErrInvalidConfig
	}
	var response pluginsdk.EventListResponse
	if err := callHost(ctx, runtime.client, "", hostEventListOp, request, &response); err != nil {
		return nil, err
	}
	if response.Events == nil {
		return []pluginsdk.PolicyEvent{}, nil
	}
	events := make([]pluginsdk.PolicyEvent, len(response.Events))
	copy(events, response.Events)
	return events, nil
}

func (runtime *hostCapabilityRuntime) InspectPolicy(ctx context.Context) (pluginsdk.PolicyControlResponse, error) {
	if runtime == nil || runtime.client == nil {
		return pluginsdk.PolicyControlResponse{}, ErrUnavailable
	}
	request := pluginsdk.PolicyControlRequest{
		Action: pluginsdk.PolicyControlInspect,
		Stage:  rateStage,
	}
	response, err := runtime.client.ControlPolicy(ctx, request)
	if err != nil {
		return pluginsdk.PolicyControlResponse{}, mapHostRuntimeError(err)
	}
	if err := response.ValidateFor(request); err != nil {
		return pluginsdk.PolicyControlResponse{}, ErrUnavailable
	}
	return response, nil
}

func (runtime *hostCapabilityRuntime) ListEntries(ctx context.Context) ([]pluginsdk.PolicyEntrySnapshot, error) {
	if runtime == nil || runtime.client == nil {
		return nil, ErrUnavailable
	}
	request := pluginsdk.PolicyControlRequest{
		Action: pluginsdk.PolicyControlListEntries,
		Stage:  rateStage,
	}
	response, err := runtime.client.ControlPolicy(ctx, request)
	if err != nil {
		return nil, mapHostRuntimeError(err)
	}
	if err := response.ValidateFor(request); err != nil {
		return nil, ErrUnavailable
	}
	entries := make([]pluginsdk.PolicyEntrySnapshot, len(response.Entries))
	copy(entries, response.Entries)
	return entries, nil
}

func bindProductionHostCapabilities(config ControllerConfig) ControllerConfig {
	client, err := pluginsdk.NewHostRuntimeClientFromEnvironment()
	if err != nil || client == nil {
		return config
	}
	runtime := newHostCapabilityRuntime(client)
	if config.Configs == nil {
		config.Configs = runtime
	}
	if config.Events == nil {
		config.Events = runtime
	}
	if config.Policy == nil {
		config.Policy = runtime
	}
	return config
}

func configOperationID(encoded []byte) string {
	sum := sha256.Sum256(encoded)
	return "rate-limit.config." + hex.EncodeToString(sum[:12])
}

func callHost(ctx context.Context, client hostRuntimeClient, operationID, operation string, payload any, result any) error {
	if client == nil {
		return ErrUnavailable
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return ErrUnavailable
	}
	var raw json.RawMessage
	if err := client.Call(ctx, pluginsdk.HostRuntimeCall{
		Operation:   operation,
		OperationID: operationID,
		Payload:     encoded,
	}, &raw); err != nil {
		return mapHostRuntimeError(err)
	}
	if result == nil || len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, result); err != nil {
		return ErrUnavailable
	}
	return nil
}

func mapHostRuntimeError(err error) error {
	if err == nil {
		return nil
	}
	var runtimeErr *pluginsdk.RuntimeError
	if errors.As(err, &runtimeErr) && runtimeErr.Code == pluginsdk.ErrorPermissionDenied {
		return ErrUnauthorized
	}
	return ErrUnavailable
}
