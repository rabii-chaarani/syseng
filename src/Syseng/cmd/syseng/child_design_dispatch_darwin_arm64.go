package main

import (
	"encoding/json"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func encodeNativeAgentCall(call contracts.AgentCall) (string, json.RawMessage, error) {
	if request, ok := call.(contracts.DesignCall); ok {
		if _, err := observationwire.NativeDesignFingerprint(request); err != nil {
			return "", nil, err
		}
		encoded, err := json.Marshal(request)
		return observationwire.DesignOperation, encoded, err
	}
	return encodeNativeGenerateSource(call)
}

func decodeNativeAgentReply(call contracts.AgentCall, raw json.RawMessage) (contracts.WorkflowReply, error) {
	if _, ok := call.(contracts.DesignCall); ok {
		var reply contracts.DesignReply
		if err := json.Unmarshal(raw, &reply); err != nil {
			return nil, err
		}
		return reply, nil
	}
	return decodeNativeSourceReply(call, raw)
}
