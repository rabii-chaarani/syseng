package broker

import (
	"encoding/json"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (scope CodexAttemptSession) matches(attempt contracts.AgentAttempt) bool {
	if attempt.Caller != scope.Caller || attempt.ProfileId != scope.ProfileID {
		return false
	}
	var parts []string
	return json.Unmarshal([]byte(attempt.AttemptId), &parts) == nil &&
		len(parts) == 2 && parts[0] == scope.SessionID && parts[1] != ""
}
