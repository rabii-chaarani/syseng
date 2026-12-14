//go:build darwin && arm64

package main

import (
	"bytes"
	"encoding/json"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
)

func captureNativeToolCall(call agentHostProfile.MCPToolCallObservation) (agentHostProfile.NativeObservationCapture, error) {
	var empty agentHostProfile.NativeObservationCapture
	message, err := jsonrpc.DecodeMessage([]byte(call.Frame))
	if err != nil {
		return empty, err
	}
	request, ok := message.(*jsonrpc.Request)
	if !ok || request.Method != "tools/call" {
		return empty, errors.New("captured native frame is not a tools/call request")
	}
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(request.Params, &params); err != nil || params.Name != call.Tool {
		return empty, errors.New("captured native tool parameters do not match the relay observation")
	}
	return agentHostProfile.NativeObservationCapture{
		RequestID: call.RequestID.Raw(), Operation: call.Tool, ActualRoute: call.Tool,
		Arguments: bytes.Clone(params.Arguments),
	}, nil
}
