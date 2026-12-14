//go:build darwin && arm64

package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func forwardCodexObservation(ctx context.Context, forward func(context.Context, contracts.HostObservationPort) error, attempt contracts.AgentAttempt) (contracts.AttemptReport, error) {
	var empty contracts.AttemptReport
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	observations := make(chan contracts.AgentAttempt, 1)
	reports := make(chan contracts.AttemptReport, 1)
	done := make(chan error, 1)
	observations <- attempt
	close(observations)
	go func() { done <- forward(ctx, contracts.HostObservationPort{Observed: observations, Report: reports}) }()

	select {
	case <-ctx.Done():
		return empty, ctx.Err()
	case err := <-done:
		if err != nil {
			return empty, err
		}
	}
	select {
	case report := <-reports:
		if report.AttemptId != attempt.AttemptId || report.Decision == "" {
			return empty, errors.New("Codex observation report does not match the request")
		}
		return report, nil
	default:
		return empty, errors.New("Codex observation peer returned no report")
	}
}
