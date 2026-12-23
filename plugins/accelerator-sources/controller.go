package acceleratorsources

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
	"github.com/sakullla/nginx-reverse-emby/plugin-sdk/go/rpcplugin"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/imagetar"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/registry"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/service"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/sourceproxy"
	"github.com/sakullla/sakullla-plugins/plugins/accelerator-sources/internal/upstream"
)

const (
	PluginID       = "accelerator-sources"
	PluginVersion  = "0.2.1"
	ProviderID     = "default"
	MaxConfigBytes = 16384
)

type GenerationService interface {
	http.Handler
	Close() error
	Metrics() Metrics
}

type Metrics = upstream.Metrics

type ServiceFactory func() (GenerationService, error)

type ControllerConfig struct {
	PackageDigest, ArtifactDigest                              string
	NewService                                                 ServiceFactory
	PrepareTimeout, ActivateTimeout, StopTimeout, DrainTimeout time.Duration
}

type generationService struct {
	service GenerationService
	once    sync.Once
}

func (value *generationService) close() {
	value.once.Do(func() { _ = value.service.Close() })
}

type Status struct {
	Generation string
	Active     bool
	Metrics    upstream.Metrics
}

type Controller struct {
	*rpcplugin.Adapter
	mu sync.RWMutex

	config               ControllerConfig
	services             *rpcplugin.GenerationSlot[*generationService]
	lastMetrics          upstream.Metrics
	sources              []registry.Source
	allowAuthPassthrough bool
}

func NewController(config ControllerConfig) (*Controller, error) {
	timeouts := (rpcplugin.Timeouts{Prepare: config.PrepareTimeout, Activate: config.ActivateTimeout, Stop: config.StopTimeout, Drain: config.DrainTimeout}).WithDefaults(rpcplugin.Timeouts{Prepare: 10 * time.Second, Activate: time.Second, Stop: 5 * time.Second, Drain: 30 * time.Second})
	controller := &Controller{config: config}
	controller.services = rpcplugin.NewGenerationSlot(func(value *generationService) {
		controller.mu.Lock()
		controller.lastMetrics = value.service.Metrics()
		controller.mu.Unlock()
		value.close()
	})
	if controller.config.NewService == nil {
		controller.config.NewService = controller.newConfiguredService
	}
	adapter, err := rpcplugin.NewAdapter(rpcplugin.Config{
		PluginID: PluginID, PluginVersion: PluginVersion,
		PackageDigest: config.PackageDigest, ArtifactDigest: config.ArtifactDigest,
		Capabilities:      []string{pluginsdk.PermissionHTTPOutbound},
		RequiredGrants:    []string{pluginsdk.PermissionHTTPOutbound},
		SupportedFeatures: []string{pluginsdk.RPCFeatureHTTPBackendProviderV1},
		RequiredFeatures:  []string{pluginsdk.RPCFeatureHTTPBackendProviderV1},
		Timeouts:          timeouts,
	}, rpcplugin.HookFuncs{PrepareFunc: controller.prepare, ActivateFunc: controller.activate, StopFunc: controller.stop})
	if err != nil {
		return nil, err
	}
	controller.Adapter = adapter
	return controller, nil
}

func (controller *Controller) newConfiguredService() (GenerationService, error) {
	sources, allowAuth := controller.snapshotConfig()
	return service.NewHandler(service.Options{
		Registry:             registry.Options{Sources: sources, AllowAuthPassthrough: allowAuth},
		SourceProxy:          sourceproxy.Options{AllowAuthPassthrough: allowAuth},
		ImageTar:             imagetar.Options{Sources: imageTarSources(sources)},
		AllowAuthPassthrough: allowAuth,
	})
}

func (controller *Controller) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if _, active := controller.services.ActiveValue(); !active {
		http.Error(writer, "provider generation is not active", http.StatusServiceUnavailable)
		return
	}
	err := controller.services.UseActive(request.Context(), func(_ context.Context, value *generationService) error {
		value.service.ServeHTTP(writer, request)
		return nil
	})
	if err != nil {
		http.Error(writer, "provider generation is unavailable", http.StatusServiceUnavailable)
	}
}

func (controller *Controller) Status() Status {
	request, _ := controller.Request()
	activeService, active := controller.services.ActiveValue()
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	status := Status{Generation: request.Generation, Active: active, Metrics: controller.lastMetrics}
	if active {
		status.Metrics = activeService.service.Metrics()
	}
	return status
}

func (controller *Controller) prepare(ctx context.Context, generation *rpcplugin.Generation, wire []byte) error {
	cfg, err := loadConfig(wire)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	controller.mu.Lock()
	controller.sources = cfg.Sources
	controller.allowAuthPassthrough = cfg.AllowAuthPassthrough
	controller.mu.Unlock()
	instance, err := controller.config.NewService()
	if err != nil {
		return err
	}
	owned := &generationService{service: instance}
	if err := controller.services.Prepare(generation, pluginsdk.PermissionHTTPOutbound, owned); err != nil {
		owned.close()
		return err
	}
	return nil
}

func (controller *Controller) activate(ctx context.Context, _ *rpcplugin.Generation) error {
	return controller.services.Activate(ctx)
}

func (controller *Controller) stop(context.Context, *rpcplugin.Generation) error {
	if instance, ok := controller.services.Clear(); ok {
		controller.mu.Lock()
		controller.lastMetrics = instance.service.Metrics()
		controller.mu.Unlock()
	}
	return nil
}

func loadConfig(wire []byte) (registry.DocumentConfig, error) {
	if len(wire) > MaxConfigBytes {
		return registry.DocumentConfig{}, errors.New("plugin configuration exceeds the canonical bound")
	}
	return registry.ConfigFromDocument(wire)
}

func loadSources(wire []byte) ([]registry.Source, error) {
	cfg, err := loadConfig(wire)
	if err != nil {
		return nil, err
	}
	return cfg.Sources, nil
}

func (controller *Controller) snapshotSources() []registry.Source {
	sources, _ := controller.snapshotConfig()
	return sources
}

func (controller *Controller) snapshotConfig() ([]registry.Source, bool) {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return cloneRegistrySources(controller.sources), controller.allowAuthPassthrough
}

func cloneRegistrySources(sources []registry.Source) []registry.Source {
	if sources == nil {
		return nil
	}
	cloned := make([]registry.Source, len(sources))
	for index, source := range sources {
		cloned[index] = source
		if source.Endpoint != nil {
			endpoint := *source.Endpoint
			cloned[index].Endpoint = &endpoint
		}
		cloned[index].Aliases = append([]string(nil), source.Aliases...)
		cloned[index].TokenHosts = append([]string(nil), source.TokenHosts...)
		cloned[index].BlobHosts = append([]string(nil), source.BlobHosts...)
	}
	return cloned
}

func imageTarSources(sources []registry.Source) map[string]imagetar.Source {
	mapped := make(map[string]imagetar.Source, len(sources))
	for _, source := range sources {
		item := imagetar.Source{
			Endpoint:     source.Endpoint,
			TokenHosts:   append([]string(nil), source.TokenHosts...),
			BlobHosts:    append([]string(nil), source.BlobHosts...),
			AllowHTTP:    source.AllowHTTP,
			AllowPrivate: source.AllowPrivate,
		}
		mapped[strings.ToLower(source.Name)] = item
		for _, alias := range source.Aliases {
			mapped[strings.ToLower(alias)] = item
		}
	}
	return mapped
}
