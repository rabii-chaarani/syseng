package agentHostProfile

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func bindSourceFingerprint(attempt *contracts.AgentAttempt, arguments json.RawMessage) {
	request, err := observationwire.DecodeSourceGenerationRequest(observationwire.SourceGenerationOperation, arguments)
	if err != nil {
		return
	}
	fingerprint, err := observationwire.SourceGenerationFingerprint(request)
	if err == nil {
		attempt.RequestFingerprint = &fingerprint
	}
}
