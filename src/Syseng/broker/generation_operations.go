package broker

import (
	"context"
	"errors"

	brokercontracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// WithGenerationOperations runs one exchange on a fresh generationOperations
// connection. Both peers must observe cancellation and finish after the final
// handoff. Returning from either peer stops the other before the call returns.
func WithGenerationOperations(parent context.Context,
	gateway func(context.Context, brokercontracts.WorkflowDispatchPortPeer) error,
	owner func(context.Context, brokercontracts.WorkflowDispatchPort) error,
) error {
	if parent == nil || gateway == nil || owner == nil {
		return errors.New("generationOperations requires a context and both endpoints")
	}
	if err := parent.Err(); err != nil {
		return err
	}
	lanes := NewConnections()
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		defer cancel()
		done <- owner(ctx, lanes.SysengBrokerArtifactGenerationWork)
	}()
	err := gateway(ctx, lanes.SysengBrokerGatewayGeneration)
	cancel()
	return errors.Join(err, <-done, parent.Err())
}
