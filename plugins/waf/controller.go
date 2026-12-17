package waf

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/rpcplugin"
)

const generationHandleScope = "ui.dynamic"

type HTTPEntryCatalog interface {
	List(context.Context, string) ([]HTTPEntry, error)
}

type OverlayWriter interface {
	SetMode(context.Context, string, string, string) error
}

type StructuredOverlayWriter interface {
	SetOverlay(context.Context, string, string, EntryOverlay) error
}

type EventSource interface {
	ListEvents(context.Context, string) ([]SecurityEvent, error)
}

type EventQuerySource interface {
	QueryEvents(context.Context, EventQuery) (EventPageResult, error)
}

type PolicyConfigStore interface {
	StoreConfig(context.Context, Configuration) error
}

type PolicyStateManager interface {
	ListBans(context.Context, string, int) (BanListResult, error)
	DeleteBan(context.Context, string, string) (bool, error)
}

type ControllerConfig struct {
	PackageDigest, ArtifactDigest                              string
	PrepareTimeout, ActivateTimeout, StopTimeout, DrainTimeout time.Duration
	Catalog                                                    HTTPEntryCatalog
	Overlays                                                   OverlayWriter
	Events                                                     EventSource
	Configs                                                    PolicyConfigStore
	PolicyState                                                PolicyStateManager
}

type Controller struct {
	*rpcplugin.Adapter
	mu          sync.RWMutex
	writeMu     sync.Mutex
	config      Configuration
	epoch       *commitEpoch
	commit      *rpcplugin.Handle[*commitEpoch]
	catalog     HTTPEntryCatalog
	overlaysW   OverlayWriter
	events      EventSource
	configs     PolicyConfigStore
	policyState PolicyStateManager
}

type commitEpoch struct {
	generation string
	live       atomic.Bool
}

func NewController(config ControllerConfig) (*Controller, error) {
	timeouts := (rpcplugin.Timeouts{Prepare: config.PrepareTimeout, Activate: config.ActivateTimeout, Stop: config.StopTimeout, Drain: config.DrainTimeout}).WithDefaults(rpcplugin.UniformTimeouts(time.Second))
	controller := &Controller{
		catalog:     config.Catalog,
		overlaysW:   config.Overlays,
		events:      config.Events,
		configs:     config.Configs,
		policyState: config.PolicyState,
	}
	adapter, err := rpcplugin.NewAdapter(rpcplugin.Config{
		PluginID: PluginID, PluginVersion: PluginVersion, PackageDigest: config.PackageDigest, ArtifactDigest: config.ArtifactDigest,
		Capabilities: requiredGrants(), RequiredGrants: requiredGrants(),
		SupportedFeatures: []string{pluginsdk.RPCFeatureDurableActionsV1},
		Timeouts:          timeouts,
	}, rpcplugin.HookFuncs{PrepareFunc: controller.prepare, ActivateFunc: controller.activate, StopFunc: controller.stop})
	if err != nil {
		return nil, err
	}
	controller.Adapter = adapter
	return controller, nil
}

func requiredGrants() []string {
	return []string{"http.rule", "ui.dynamic", "event.emit", "storage.read", "storage.write"}
}

func (controller *Controller) prepare(ctx context.Context, generation *rpcplugin.Generation, config []byte) error {
	parsed, err := ParseConfiguration(config)
	if err != nil {
		return err
	}
	epoch := &commitEpoch{generation: generation.ID()}
	epoch.live.Store(true)
	handle, err := rpcplugin.BindHandle(generation, generationHandleScope, epoch, func(epoch *commitEpoch) {
		epoch.live.Store(false)
		controller.mu.Lock()
		if controller.epoch == epoch {
			controller.config = Configuration{}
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

func (controller *Controller) activate(context.Context, *rpcplugin.Generation) error {
	return nil
}

func (controller *Controller) stop(context.Context, *rpcplugin.Generation) error {
	controller.mu.Lock()
	if controller.epoch != nil {
		controller.epoch.live.Store(false)
	}
	controller.config = Configuration{}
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

func (controller *Controller) currentMode() string {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.config.EffectiveDefaultMode()
}

func (controller *Controller) mutateConfig(ctx context.Context, mutate func(*Configuration) error) (Configuration, error) {
	controller.writeMu.Lock()
	defer controller.writeMu.Unlock()

	controller.mu.RLock()
	epoch := controller.epoch
	live := epoch != nil && epoch.live.Load()
	next := cloneConfiguration(controller.config)
	controller.mu.RUnlock()
	if !live {
		return Configuration{}, ErrUnavailable
	}

	if mutate != nil {
		if err := mutate(&next); err != nil {
			return Configuration{}, err
		}
	}
	if err := next.Validate(); err != nil {
		return Configuration{}, err
	}
	wire := next.canonicalizeForWire()
	if controller.configs == nil {
		return Configuration{}, ErrUnavailable
	}
	if err := controller.configs.StoreConfig(ctx, wire); err != nil {
		return Configuration{}, err
	}

	controller.mu.Lock()
	defer controller.mu.Unlock()
	if controller.epoch != epoch || !epoch.live.Load() {
		return Configuration{}, ErrUnavailable
	}
	controller.config = cloneConfiguration(wire)
	return cloneConfiguration(wire), nil
}

func (controller *Controller) replaceConfig(ctx context.Context, next Configuration) error {
	_, err := controller.mutateConfig(ctx, func(cfg *Configuration) error {
		*cfg = cloneConfiguration(next)
		return nil
	})
	return err
}
