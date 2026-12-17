package ratelimit

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const (
	hostInstanceConfigOp = pluginsdk.HostRuntimeInstanceConfig
	hostEventListOp      = pluginsdk.HostRuntimeEventList
)

var (
	rateStage          = pluginsdk.PolicyStageIdentity{Kind: pluginsdk.PolicyOverlayStageRate}
	operationSeq       atomic.Uint64
	operationBootNonce = initOperationBootNonce()
)

type operationKeyContextKey struct{}

func initOperationBootNonce() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		binary.BigEndian.PutUint64(raw[:8], uint64(time.Now().UnixNano()))
	}
	return hex.EncodeToString(raw[:])
}

func withOperationKey(ctx context.Context, key string) context.Context {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return ctx
	}
	return context.WithValue(ctx, operationKeyContextKey{}, trimmed)
}

func operationKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	value, _ := ctx.Value(operationKeyContextKey{}).(string)
	return strings.TrimSpace(value)
}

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
	if err := callHost(ctx, runtime.client, configOperationID(ctx), hostInstanceConfigOp, request, &response); err != nil {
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

func configOperationID(ctx context.Context) string {
	if key := operationKeyFromContext(ctx); key != "" {
		sum := sha256.Sum256([]byte(key))
		return "rate-limit.config.op." + hex.EncodeToString(sum[:16])
	}
	seq := operationSeq.Add(1)
	return fmt.Sprintf("rate-limit.config.%s.%d", operationBootNonce, seq)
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
