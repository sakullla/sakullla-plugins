package dockerapp

import (
	"context"
	"io"
	"os"
	"strings"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const CIHandshakeFlag = pluginsdk.RPCHandshakeProbeFlag

func productionControllerConfig() ControllerConfig {
	config := bindProductionHostCapabilities(ControllerConfig{})
	if rt, ok := config.UIEngineSource.(*hostCapabilityRuntime); ok && rt != nil {
		if config.UIServiceAction == nil {
			config.UIServiceAction = rt
		}
		if config.UILogOptions == nil {
			config.UILogOptions = rt
		}
		if config.UINodeStats == nil {
			config.UINodeStats = rt
		}
		if config.UIContainerInspect == nil {
			config.UIContainerInspect = rt
		}
		if config.UINodeResources == nil {
			config.UINodeResources = rt
		}
		if config.UIUnmanaged == nil {
			config.UIUnmanaged = rt
		}
		if !agentExecutionFace() {
			if config.UIActivityState == nil {
				config.UIActivityState = rt
			}
			if config.UIAppMetaState == nil {
				config.UIAppMetaState = rt
			}
			if config.UITemplateState == nil {
				config.UITemplateState = rt
			}
			if config.UIScheduleState == nil {
				config.UIScheduleState = rt
			}
			if config.UIEventEmitter == nil {
				config.UIEventEmitter = rt.NewEventEmitter()
			}
		}
	}
	if config.SchedulerInterval == 0 && !agentExecutionFace() {
		config.SchedulerInterval = defaultSchedulerInterval
	}
	return config
}

func runtimeServices() pluginsdk.RPCServiceDeclaration {
	services := pluginsdk.RPCServiceDeclaration{UI: true, UIOptional: true}
	if agentExecutionFace() {
		// Agent still receives NRE_PLUGIN_UI_ENDPOINT because ui.route is on the
		// package. Serving UI there races the RPC listener; the first failed
		// server cancels its sibling and the host excludes the candidate.
		services.UI = false
	}
	return services
}

func agentExecutionFace() bool {
	if strings.TrimSpace(os.Getenv("NRE_PLUGIN_DOCKER_PROXY_ENDPOINT")) != "" {
		return true
	}
	return pluginsdk.AgentExecutionFace()
}

func supportedFeatures() []string {
	return pluginsdk.RPCFeaturesWithExecutionScope([]string{
		pluginsdk.RPCFeatureDurableActionsV1,
		pluginsdk.RPCFeatureScopedSecretsV1,
		pluginsdk.RPCFeatureRuntimeIdentityV1,
	})
}

func RunEntrypoint(ctx context.Context, args []string, output io.Writer) error {
	declaration := pluginsdk.RPCPluginDeclaration{
		PluginID: PluginID, PluginVersion: PluginVersion,
		RequiredCapabilities: requiredGrants(),
		SupportedFeatures:    supportedFeatures(),
	}
	return pluginsdk.RunRPCEntrypoint(ctx, args, output, pluginsdk.RPCEntrypointConfig{
		Declaration: declaration,
		NewProbeLifecycle: func(request pluginsdk.RPCHandshakeRequest) (pluginsdk.RPCLifecycle, error) {
			return NewController(ControllerConfig{
				PackageDigest: request.PackageDigest, ArtifactDigest: request.ArtifactDigest,
				Admission: TypedHandleAdmissionFunc(func(context.Context, pluginsdk.RPCHandshakeRequest, []App) (PreparedAdmission, error) {
					return PreparedAdmissionFuncs{}, nil
				}),
			})
		},
		NewRuntimeLifecycle: func() (pluginsdk.RPCLifecycle, error) { return NewController(productionControllerConfig()) },
		Services:            runtimeServices(),
	})
}
