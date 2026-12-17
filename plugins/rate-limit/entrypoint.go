package ratelimit

import (
	"context"
	"io"

	pluginsdk "github.com/sakullla/nginx-reverse-emby/plugin-sdk/go"
)

const CIHandshakeFlag = pluginsdk.RPCHandshakeProbeFlag

// dualFaceRuntimeServices declares the rate-limit management-face UI service.
// The Agent policy face is the nested wasm-policy guest; it must not bind a UI socket.
func dualFaceRuntimeServices() pluginsdk.RPCServiceDeclaration {
	if pluginsdk.AgentExecutionFace() {
		return pluginsdk.RPCServiceDeclaration{}
	}
	return pluginsdk.RPCServiceDeclaration{UI: true, UIOptional: true}
}

func rateLimitHandshakeDeclaration() pluginsdk.RPCPluginDeclaration {
	return pluginsdk.RPCPluginDeclaration{
		PluginID:             PluginID,
		PluginVersion:        PluginVersion,
		RequiredCapabilities: requiredGrants(),
		SupportedFeatures:    supportedFeatures(),
	}
}

func newProbeController(request pluginsdk.RPCHandshakeRequest) (pluginsdk.RPCLifecycle, error) {
	return NewController(ControllerConfig{
		PackageDigest:  request.PackageDigest,
		ArtifactDigest: request.ArtifactDigest,
	})
}

func newRuntimeController() (pluginsdk.RPCLifecycle, error) {
	return NewController(bindProductionHostCapabilities(ControllerConfig{}))
}

func RunEntrypoint(ctx context.Context, args []string, output io.Writer) error {
	return pluginsdk.RunRPCEntrypoint(ctx, args, output, pluginsdk.RPCEntrypointConfig{
		Declaration:         rateLimitHandshakeDeclaration(),
		NewProbeLifecycle:   newProbeController,
		NewRuntimeLifecycle: newRuntimeController,
		Services:            dualFaceRuntimeServices(),
	})
}
