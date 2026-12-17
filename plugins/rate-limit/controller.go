package ratelimit

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/rpcplugin"
)

const generationHandleScope = "ui.dynamic"

type EventFilter struct {
	AgentID     string
	Path        string
	Disposition string
	Since       string
	Until       string
	Limit       int
}

type ConfigStore interface {
	StoreConfig(context.Context, Configuration) error
}

type EventSource interface {
	ListEvents(context.Context, EventFilter) ([]pluginsdk.PolicyEvent, error)
}

type PolicyInspector interface {
	InspectPolicy(context.Context) (pluginsdk.PolicyControlResponse, error)
	ListEntries(context.Context) ([]pluginsdk.PolicyEntrySnapshot, error)
}

type ControllerConfig struct {
	PackageDigest, ArtifactDigest                              string
	PrepareTimeout, ActivateTimeout, StopTimeout, DrainTimeout time.Duration
	Configs                                                    ConfigStore
	Events                                                     EventSource
	Policy                                                     PolicyInspector
}

type Controller struct {
	*rpcplugin.Adapter
	mu      sync.RWMutex
	config  Configuration
	epoch   *commitEpoch
	commit  *rpcplugin.Handle[*commitEpoch]
	configs ConfigStore
	events  EventSource
	policy  PolicyInspector
}

type commitEpoch struct {
	generation string
	live       atomic.Bool
}

func requiredGrants() []string {
	return []string{"ui.dynamic", "storage.read", "storage.write", "event.emit"}
}

func supportedFeatures() []string {
	grants := append(
		requiredGrants(),
		string(pluginsdk.CapabilityPolicyControl),
		string(pluginsdk.CapabilityPolicyEntryOverlays),
	)
	features := pluginsdk.RPCFeaturesWithExecutionScope(
		pluginsdk.RequiredRPCFeaturesForExtensions(
			grants,
			[]string{pluginsdk.ExtensionUIRoute, pluginsdk.ExtensionHTTPRequest, pluginsdk.ExtensionL4Accept},
		),
	)
	hasDurable := false
	for _, feature := range features {
		if feature == pluginsdk.RPCFeatureDurableActionsV1 {
			hasDurable = true
			break
		}
	}
	if !hasDurable {
		features = append(features, pluginsdk.RPCFeatureDurableActionsV1)
	}
	return features
}

func NewController(config ControllerConfig) (*Controller, error) {
	timeouts := (rpcplugin.Timeouts{
		Prepare:  config.PrepareTimeout,
		Activate: config.ActivateTimeout,
		Stop:     config.StopTimeout,
		Drain:    config.DrainTimeout,
	}).WithDefaults(rpcplugin.UniformTimeouts(time.Second))
	controller := &Controller{
		config:  DefaultConfiguration(),
		configs: config.Configs,
		events:  config.Events,
		policy:  config.Policy,
	}
	adapter, err := rpcplugin.NewAdapter(rpcplugin.Config{
		PluginID:          PluginID,
		PluginVersion:     PluginVersion,
		PackageDigest:     config.PackageDigest,
		ArtifactDigest:    config.ArtifactDigest,
		Capabilities:      requiredGrants(),
		RequiredGrants:    requiredGrants(),
		SupportedFeatures: supportedFeatures(),
		Timeouts:          timeouts,
	}, rpcplugin.HookFuncs{
		PrepareFunc:  controller.prepare,
		ActivateFunc: controller.activate,
		StopFunc:     controller.stop,
	})
	if err != nil {
		return nil, err
	}
	controller.Adapter = adapter
	return controller, nil
}

func (controller *Controller) prepare(ctx context.Context, generation *rpcplugin.Generation, raw []byte) error {
	parsed, err := ParseConfiguration(raw)
	if err != nil {
		return err
	}
	epoch := &commitEpoch{generation: generation.ID()}
	epoch.live.Store(true)
	handle, err := rpcplugin.BindHandle(generation, generationHandleScope, epoch, func(epoch *commitEpoch) {
		epoch.live.Store(false)
		controller.mu.Lock()
		if controller.epoch == epoch {
			controller.config = DefaultConfiguration()
			controller.commit = nil
			controller.epoch = nil
		}
		controller.mu.Unlock()
	})
	if err != nil {
		return err
	}
	return handle.Use(ctx, func(ctx context.Context, epoch *commitEpoch) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		controller.mu.Lock()
		defer controller.mu.Unlock()
		if !epoch.live.Load() {
			return rpcplugin.ErrRevoked
		}
		controller.config = cloneConfiguration(parsed)
		controller.commit = handle
		controller.epoch = epoch
		return nil
	})
}

func (*Controller) activate(context.Context, *rpcplugin.Generation) error {
	return nil
}

func (controller *Controller) stop(context.Context, *rpcplugin.Generation) error {
	controller.mu.Lock()
	controller.config = DefaultConfiguration()
	controller.commit = nil
	controller.epoch = nil
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) uiReady() bool {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.epoch != nil && controller.epoch.live.Load()
}

func (controller *Controller) currentConfig() Configuration {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return cloneConfiguration(controller.config)
}

func (controller *Controller) replaceConfig(ctx context.Context, next Configuration) error {
	if err := next.Validate(); err != nil {
		return err
	}
	if controller.configs == nil {
		return ErrUnavailable
	}
	if err := controller.configs.StoreConfig(ctx, next); err != nil {
		return err
	}
	controller.mu.Lock()
	controller.config = cloneConfiguration(next)
	controller.mu.Unlock()
	return nil
}

func (controller *Controller) resetConfig(ctx context.Context) (Configuration, error) {
	defaults := DefaultConfiguration()
	if err := controller.replaceConfig(ctx, defaults); err != nil {
		return Configuration{}, err
	}
	return defaults, nil
}
