package broker

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// CodexAttemptSession is supplied by the deployment that enrolls both roles.
type CodexAttemptSession struct {
	Caller    contracts.AuthenticatedCaller
	ProfileID string
	SessionID string
}

func (scope CodexAttemptSession) valid() bool {
	return authorizedUnixAgentCaller(scope.Caller) &&
		strings.TrimSpace(scope.ProfileID) != "" && strings.TrimSpace(scope.SessionID) != ""
}
