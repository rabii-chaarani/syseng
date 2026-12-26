//go:build darwin && arm64

package broker

import (
	"context"
	"crypto/rand"
	"errors"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
)

func (routes nativeGoSourceRoutes) runPairedInvocation(peer context.Context, slot *codexAttemptSlot, call contracts.AgentDispatch, writer *nativeSourceWriter) error {
	work, stopWork := context.WithTimeout(slot.ctx, routes.timeout)
	defer stopWork()
	detach := context.AfterFunc(peer, stopWork)
	defer detach()
	if err := awaitNativeSourceObservation(work, peer, slot); err != nil {
		return err
	}
	invocationID := "source-" + rand.Text()
	writer.invocationID = invocationID
	writer.attemptID = call.Attempt.AttemptId
	writer.observer = slot.observation.ctx
	var report contracts.AttemptReport
	var err error
	if observationwire.IsExamination(call.Attempt.Operation) {
		report, err = routes.runExamination(work, call, slot.observation.attempt, writer)
	} else {
		report, err = routes.runNativeInvocation(work, call, slot.observation.attempt, invocationID, writer)
	}
	stopWork()
	return errors.Join(err, reportSettledNativeSourceAttempt(slot, report, writer, routes.timeout))
}

func awaitNativeSourceObservation(work, peer context.Context, slot *codexAttemptSlot) error {
	select {
	case <-work.Done():
		return work.Err()
	case <-slot.observed:
		return errors.Join(work.Err(), peer.Err(), slot.observation.ctx.Err())
	}
}
