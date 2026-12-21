package agentHostProfile

import (
	"bufio"
	"context"
	"errors"
	"fmt"
)

var errObservationUnavailable = errors.New("connect to host observation broker")

type observationEnvelope struct {
	Channel string          `json:"channel"`
	Payload observedAttempt `json:"payload"`
}

// Caller is omitted because the broker binds identity from the authenticated socket peer.
type observedAttempt struct {
	AttemptId          string  `json:"attemptId"`
	ProfileId          string  `json:"profileId"`
	Operation          string  `json:"operation"`
	ActualRoute        string  `json:"actualRoute"`
	RequestFingerprint *string `json:"requestFingerprint,omitzero"`
}

func exchangeObservation(ctx context.Context, connector ProtectedConnector, request observationEnvelope) ([]byte, error) {
	conn, err := connector(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errObservationUnavailable, err)
	}
	if conn == nil {
		return nil, errors.New("protected host observation connector returned no connection")
	}
	defer conn.Close()
	stopClose := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClose()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := writeObservationRequest(conn, request); err != nil {
		return nil, observationIOError(ctx, "send host observation", err)
	}
	frame, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return nil, observationIOError(ctx, "read host observation report", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return frame, nil
}

func observationIOError(ctx context.Context, operation string, err error) error {
	if contextErr := ctx.Err(); contextErr != nil {
		return contextErr
	}
	return fmt.Errorf("%s: %w", operation, err)
}
