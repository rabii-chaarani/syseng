//go:build darwin && arm64

package broker

import (
	"context"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (routes nativeGoSourceRoutes) dispatch(peer context.Context, call contracts.AgentDispatch, writer *nativeSourceWriter) error {
	if !routes.attempts.scope.matches(call.Attempt) {
		return errors.New("source dispatch is outside its enrolled session")
	}
	slot, err := routes.attempts.registerDispatch(peer, call.Attempt)
	if err != nil {
		return err
	}
	defer routes.attempts.retireAttempt(call.Attempt.AttemptId, slot)
	return routes.runPairedInvocation(peer, slot, call, writer)
}
