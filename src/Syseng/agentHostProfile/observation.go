package agentHostProfile

import (
	"context"
	"errors"
	"net"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// ProtectedConnector opens a fresh authenticated broker connection for each call.
type ProtectedConnector func(context.Context) (net.Conn, error)

// ObservationSender submits host attempts through its trusted profile connector.
type ObservationSender struct {
	connector ProtectedConnector
}

// NewObservationSender binds a profile to its protected connector once.
func NewObservationSender(connector ProtectedConnector) (ObservationSender, error) {
	if connector == nil {
		return ObservationSender{}, errors.New("host observation sender requires a protected connector")
	}
	return ObservationSender{connector: connector}, nil
}

// Send returns the report correlated to one observed attempt.
func (s ObservationSender) Send(ctx context.Context, attempt contracts.AgentAttempt) (contracts.AttemptReport, error) {
	return sendObservation(ctx, s.connector, attempt)
}

func sendObservation(ctx context.Context, connector ProtectedConnector, attempt contracts.AgentAttempt) (contracts.AttemptReport, error) {
	var empty contracts.AttemptReport
	if ctx == nil || connector == nil {
		return empty, errors.New("host observation sender requires a context and protected connector")
	}
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	request := observationEnvelope{Channel: "host.observation", Payload: observedAttempt{
		AttemptId: attempt.AttemptId, ProfileId: attempt.ProfileId, Operation: attempt.Operation,
		ActualRoute: attempt.ActualRoute, RequestFingerprint: attempt.RequestFingerprint,
	}}
	frame, err := exchangeObservation(ctx, connector, request)
	if err != nil {
		return empty, err
	}
	return decodeObservationReport(frame, attempt.AttemptId)
}
