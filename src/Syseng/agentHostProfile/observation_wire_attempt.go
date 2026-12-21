package agentHostProfile

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (wire ObservationWire) observedAttempt(capture NativeObservationCapture) (contracts.AgentAttempt, error) {
	var empty contracts.AgentAttempt
	if !utf8.ValidString(capture.Operation) || strings.TrimSpace(capture.Operation) == "" ||
		!utf8.ValidString(capture.ActualRoute) || strings.TrimSpace(capture.ActualRoute) == "" {
		return empty, errors.New("native observation capture requires an operation and actual route")
	}
	attemptID, err := observationwire.ScopeSessionRequestID(wire.sessionID, capture.RequestID)
	if err != nil {
		return empty, err
	}
	attempt := contracts.AgentAttempt{
		ProfileId: wire.profileID, AttemptId: attemptID,
		Operation: capture.Operation, ActualRoute: capture.ActualRoute,
	}
	request, err := observationwire.DecodeCatalogCall(capture.Operation, capture.Arguments)
	switch {
	case errors.Is(err, observationwire.ErrUnknownTool):
		// An observation of a non-catalog host route may have its own evidence.
		attempt.RequestFingerprint = capture.RequestFingerprint
	case err == nil:
		if fingerprint, err := observationwire.CatalogFingerprint(capture.Operation, request); err == nil {
			attempt.RequestFingerprint = &fingerprint
		}
	}
	return attempt, nil
}
