//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"net"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ServeUnixAgentDispatch starts a typed dispatch-only listener. The catalog
// decodes calls and binds their operation and fingerprint before forwarding.
func ServeUnixAgentDispatch(ctx context.Context, path string,
	resolve func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error),
	session UnixAgentDispatchSession,
	decode func(string, json.RawMessage) (contracts.AgentCall, error),
	bind func(contracts.AgentCall) (string, string, error),
	forward func(context.Context, contracts.AgentDispatchPort) error,
) error {
	if resolve == nil || decode == nil || bind == nil || forward == nil || !session.valid() {
		return errors.New("native agent dispatch is not configured")
	}
	return ServeUnix(ctx, path, requireBoundUnixAgentCaller(session.Caller, resolve), UnixHandlers{
		dedicatedAgentDispatch: true,
		AgentDispatch: func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
			agent, err := session.decode(payload, caller, decode, bind)
			if err != nil {
				return nil, err
			}
			return forwardUnixAgentDispatch(ctx, forward, agent)
		},
	})
}
