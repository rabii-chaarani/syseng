package broker

import (
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (scope CodexAttemptSession) matches(attempt contracts.AgentAttempt) bool {
	if attempt.Caller != scope.Caller || attempt.ProfileId != scope.ProfileID {
		return false
	}
	return observationwire.MatchesSession(scope.SessionID, attempt.AttemptId)
}
