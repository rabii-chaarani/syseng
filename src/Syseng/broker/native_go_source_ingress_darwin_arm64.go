//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

const nativeGoSourceTool = "syseng_generate_source"

func (routes nativeGoSourceRoutes) dispatchHandlers(cfg NativeGoSourceConfig) UnixHandlers {
	return UnixHandlers{
		dedicatedAgentDispatch: true,
		liveSourceDispatch:     true,
		AgentDispatch:          liveSourceDispatchHandler(nativeGoDispatchSession(cfg), routes, cfg.DesignEnabled),
	}
}

func liveSourceDispatchHandler(session UnixAgentDispatchSession, routes nativeGoSourceRoutes, designEnabled bool) unixHandler {
	return func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		writer, ok := ctx.Value(nativeSourceWriterKey{}).(*nativeSourceWriter)
		if !ok {
			return nil, errors.New("native source dispatch requires a protected writer")
		}
		call, err := decodeNativeAgentDispatch(session, payload, caller, designEnabled, routes.examine != nil)
		if err != nil {
			return nil, err
		}
		return nil, routes.dispatch(ctx, call, writer)
	}
}

func decodeNativeSourceCall(tool string, arguments json.RawMessage) (contracts.AgentCall, error) {
	return observationwire.DecodeSourceGenerationRequest(tool, arguments)
}

func bindNativeGenerateSource(call contracts.AgentCall) (string, string, error) {
	request, ok := call.(contracts.GenerateSource)
	if !ok {
		return "", "", errors.New("source generation expected its typed request")
	}
	fingerprint, err := observationwire.SourceGenerationFingerprint(request)
	return nativeGoSourceTool, fingerprint, err
}
