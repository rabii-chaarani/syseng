//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// NewCodexObservationHandler registers the typed host-observation endpoint.
// ServeUnix supplies the associated caller resolved from the protected peer.
func NewCodexObservationHandler(forward func(context.Context, contracts.HostObservationPort) error) func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error) {
	return func(ctx context.Context, caller contracts.AuthenticatedCaller, payload json.RawMessage) (json.RawMessage, error) {
		if forward == nil || !authorizedObservationCaller(caller) {
			return nil, errors.New("trusted Codex observation endpoint is unavailable")
		}
		attempt, err := decodeCodexObservation(payload)
		if err != nil {
			return nil, err
		}
		attempt.Caller = caller
		report, err := forwardCodexObservation(ctx, forward, attempt)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return json.Marshal(report)
	}
}

func authorizedObservationCaller(caller contracts.AuthenticatedCaller) bool {
	return caller.Role == contracts.CallerRoleAgent && strings.TrimSpace(caller.PrincipalId) != "" &&
		strings.TrimSpace(caller.ProjectId) != ""
}
