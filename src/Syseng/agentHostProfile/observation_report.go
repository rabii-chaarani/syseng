package agentHostProfile

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func decodeObservationReport(frame []byte, attemptID string) (contracts.AttemptReport, error) {
	var empty contracts.AttemptReport
	payload, err := decodeObservationEnvelope(frame)
	if err != nil {
		return empty, err
	}
	return decodeAttemptReport(payload, attemptID)
}
