//go:build darwin && arm64

package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestNativeDispatchRejectsMalformedEnrolledSessionIdentity(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	caller := fixtureObservedCaller()

	start := func(sessionID string) error {
		return broker.ServeUnixAgentDispatch(ctx, "/private/tmp/unopened-native-probe",
			func(context.Context, *net.UnixConn) (contracts.AuthenticatedCaller, error) { return caller, nil },
			broker.UnixAgentDispatchSession{Caller: caller, ProfileID: "test", Route: "mcp", SessionID: sessionID},
			func(string, json.RawMessage) (contracts.AgentCall, error) { return nil, nil },
			nativeDispatchBinder,
			func(context.Context, contracts.AgentDispatchPort) error { return nil },
		)
	}

	if err := start("literal-valid-\uFFFD"); !errors.Is(err, context.Canceled) {
		t.Fatalf("valid Unicode enrollment failed before reaching canceled transport: %v", err)
	}
	if err := start("literal-valid-\xff"); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("malformed UTF-8 enrollment reached the transport: %v", err)
	}
}
