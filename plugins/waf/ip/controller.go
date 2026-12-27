// Package ippolicy implements the IP policy management API of the WAF.
// WAF owns the SDK lifecycle, authorization handle, host client and UI route.
package ippolicy

import (
	"context"
	"sync"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

type RuntimeClient interface {
	ControlPolicy(context.Context, pluginsdk.PolicyControlRequest) (pluginsdk.PolicyControlResponse, error)
	ManageDatasetBinding(context.Context, pluginsdk.DatasetBindingRequest) (pluginsdk.DatasetBindingResponse, error)
	ControlDataset(context.Context, string, pluginsdk.DatasetControlRequest) (pluginsdk.DatasetControlResponse, error)
	DatasetStatus(context.Context, pluginsdk.DatasetStatusRequest) (pluginsdk.DatasetStatusResponse, error)
	DatasetCatalog(context.Context, pluginsdk.DatasetCatalogRequest) (pluginsdk.DatasetCatalogResponse, error)
	Call(context.Context, pluginsdk.HostRuntimeCall, any) error
}

type Controller struct {
	mu      sync.RWMutex
	writes  sync.Mutex
	config  Configuration
	runtime RuntimeClient
}

// NewController is scoped to the WAF generation that prepared config.
func NewController(runtime RuntimeClient, config Configuration) *Controller {
	return &Controller{runtime: runtime, config: cloneConfiguration(config)}
}

func (controller *Controller) currentConfig() Configuration {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return cloneConfiguration(controller.config)
}

func (controller *Controller) rememberConfig(config Configuration) {
	controller.mu.Lock()
	controller.config = cloneConfiguration(config)
	controller.mu.Unlock()
}
