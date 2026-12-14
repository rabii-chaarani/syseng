//go:build darwin && arm64

package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"

	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func newAgentDispatchSender(socketPath string) (*codexAdapter.AgentDispatchSender, error) {
	if !filepath.IsAbs(socketPath) {
		return nil, errors.New("agent dispatch socket path must be absolute")
	}
	dialer := &net.Dialer{}
	return codexAdapter.NewAgentDispatchSender(
		func(ctx context.Context) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socketPath)
		},
		encodeNativeGenerateSource,
		decodeNativeSourceReply,
	)
}

func encodeNativeGenerateSource(call contracts.AgentCall) (string, json.RawMessage, error) {
	var request contracts.GenerateSource
	switch typed := call.(type) {
	case contracts.GenerateSource:
		request = typed
	case *contracts.GenerateSource:
		if typed == nil {
			return "", nil, errors.New("nil source generation request")
		}
		request = *typed
	default:
		return "", nil, errors.New("unexpected agent call at native MCP adapter")
	}
	encoded, err := json.Marshal(request)
	return observationwire.SourceGenerationOperation, encoded, err
}

func decodeNativeSourceReply(call contracts.AgentCall, raw json.RawMessage) (contracts.WorkflowReply, error) {
	switch call.(type) {
	case contracts.GenerateSource, *contracts.GenerateSource:
		var reply contracts.SourceGenerationReply
		if err := json.Unmarshal(raw, &reply); err != nil {
			return nil, err
		}
		return reply, nil
	default:
		return nil, errors.New("unexpected workflow reply type at native MCP adapter")
	}
}
