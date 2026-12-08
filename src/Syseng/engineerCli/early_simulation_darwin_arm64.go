package engineerCli

import (
	"context"
	"fmt"
	"io"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// RunUnixEarlySimulation runs the early simulation command through the configured protected broker.
func RunUnixEarlySimulation(ctx context.Context, args []string, socket string, writer io.Writer) error {
	if ctx == nil || writer == nil {
		return fmt.Errorf("early simulation requires a context and output writer")
	}
	if len(args) == 0 || args[0] != contracts.EarlySimulationOperation {
		return fmt.Errorf("unsupported engineer command")
	}
	return runEarlySimulation(ctx, args[1:], func(ctx context.Context, request contracts.RequestEarlySimulation) (contracts.WorkflowReply, error) {
		return broker.RequestUnixEarlySimulation(ctx, socket, request)
	}, writer)
}
