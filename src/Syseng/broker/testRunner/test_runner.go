package testRunner

import (
	"context"

	contracts "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
)

// Run forwards selected checks to the trusted execution peer and returns its evidence unchanged.
func Run(ctx context.Context, port contracts.VerificationExecutionPort, execute func(context.Context, contracts.VerificationTarget) contracts.RunnerObservation) {
	for {
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case target, ok := <-port.Target:
			if !ok || ctx.Err() != nil {
				return
			}

			var result contracts.RunnerObservation
			if execute == nil {
				cause := "trusted execution peer is unavailable"
				result.LaunchCause = &cause
			} else {
				result = execute(ctx, target)
			}

			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case port.Result <- result:
			}
		}
	}
}
