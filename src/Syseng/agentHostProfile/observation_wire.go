package agentHostProfile

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

// NewObservationWire fixes the deployment-owned profile and request-ID session.
func NewObservationWire(sender ObservationSender, profileID, sessionID string) (ObservationWire, error) {
	if sender.connector == nil || !utf8.ValidString(profileID) || strings.TrimSpace(profileID) == "" ||
		!observationwire.ValidSessionID(sessionID) {
		return ObservationWire{}, errors.New("native observation wire requires a sender, profile, and session")
	}
	return ObservationWire{sender: sender, profileID: profileID, sessionID: sessionID}, nil
}

// Observe sends the captured request through its protected connection.
func (wire ObservationWire) Observe(ctx context.Context, capture NativeObservationCapture) (contracts.AttemptReport, error) {
	attempt, err := wire.observedAttempt(capture)
	if err != nil {
		return contracts.AttemptReport{}, err
	}
	return wire.sender.Send(ctx, attempt)
}
