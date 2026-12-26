package broker

import (
	"encoding/json"
	"errors"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func decodeNativeAgentDispatch(session UnixAgentDispatchSession, payload json.RawMessage, caller contracts.AuthenticatedCaller, designEnabled, examinationEnabled bool) (contracts.AgentDispatch, error) {
	call, err := session.decode(payload, caller, nativeAgentDecoder(designEnabled, examinationEnabled), bindNativeSourceCall)
	if err == nil && (call.Attempt.Operation == observationwire.DesignOperation || observationwire.IsExamination(call.Attempt.Operation)) {
		// Only the fixed operation enabled by host configuration can select this route.
		call.Attempt.ActualRoute = call.Attempt.Operation
	}
	return call, err
}

func nativeAgentDecoder(designEnabled, examinationEnabled bool) func(string, json.RawMessage) (contracts.AgentCall, error) {
	return func(tool string, arguments json.RawMessage) (contracts.AgentCall, error) {
		if examinationEnabled && observationwire.NativeExaminationEnabled() && observationwire.IsExamination(tool) {
			return observationwire.DecodeCatalogCall(tool, arguments)
		}
		if tool != observationwire.DesignOperation {
			return decodeNativeSourceCall(tool, arguments)
		}
		if !designEnabled {
			return nil, errors.New("native design is disabled")
		}
		return observationwire.DecodeNativeDesignCall(arguments)
	}
}

func bindNativeSourceCall(call contracts.AgentCall) (string, string, error) {
	if design, ok := call.(contracts.DesignCall); ok {
		fingerprint, err := observationwire.NativeDesignFingerprint(design)
		return observationwire.DesignOperation, fingerprint, err
	}
	switch call.(type) {
	case contracts.ExamineCodebase, contracts.ValidateDrafts:
		return gateway.BindCatalogCall(call)
	}
	return bindNativeGenerateSource(call)
}
