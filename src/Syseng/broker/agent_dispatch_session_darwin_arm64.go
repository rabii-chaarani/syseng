//go:build darwin && arm64

package broker

import (
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// UnixAgentDispatchSession is the deployment-controlled adapter enrollment for
// one dedicated listener. The resolver must verify the adapter process itself.
type UnixAgentDispatchSession struct {
	Caller    contracts.AuthenticatedCaller
	ProfileID string
	Route     string
	SessionID string
}

func (session UnixAgentDispatchSession) valid() bool {
	return authorizedUnixAgentCaller(session.Caller) && validUnixAgentSessionID(session.SessionID) &&
		strings.TrimSpace(session.ProfileID) != "" && strings.TrimSpace(session.Route) != ""
}
