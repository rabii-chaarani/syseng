package agentHostProfile_test

import (
	"context"
	"errors"
	"net"
	"testing"

	agentHostProfile "github.com/rabii-chaarani/syseng/src/Syseng/agentHostProfile"
)

func TestObservationWireRejectsInvalidConfigurationAndTypedID(t *testing.T) {
	connectorCalls := 0
	sender, err := agentHostProfile.NewObservationSender(func(context.Context) (net.Conn, error) {
		connectorCalls++
		return nil, errors.New("unexpected connection")
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name      string
		sender    agentHostProfile.ObservationSender
		profile   string
		sessionID string
	}{
		{name: "missing sender", profile: "codex", sessionID: "session"},
		{name: "missing profile", sender: sender, sessionID: "session"},
		{name: "missing session", sender: sender, profile: "codex"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := agentHostProfile.NewObservationWire(test.sender, test.profile, test.sessionID); err == nil {
				t.Fatal("NewObservationWire() accepted an incomplete trusted configuration")
			}
		})
	}

	wire, err := agentHostProfile.NewObservationWire(sender, "codex", "session")
	if err != nil {
		t.Fatal(err)
	}
	for _, requestID := range []any{uint64(7), float64(7), string([]byte{0xff})} {
		if _, err := wire.Observe(t.Context(), agentHostProfile.NativeObservationCapture{
			RequestID: requestID, Operation: "inspect_workspace", ActualRoute: "native-shell",
		}); err == nil {
			t.Errorf("Observe() accepted unsupported or malformed request ID %#v", requestID)
		}
	}
	if connectorCalls != 0 {
		t.Fatalf("protected connector called %d times for invalid configuration or IDs", connectorCalls)
	}
}
