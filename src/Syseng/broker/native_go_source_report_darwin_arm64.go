//go:build darwin && arm64

package broker

import (
	"context"
	"errors"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"time"
)

func reportSettledNativeSourceAttempt(slot *codexAttemptSlot, report contracts.AttemptReport, writer *nativeSourceWriter, bound time.Duration) error {
	if report.Decision == "" {
		return nil
	}
	if writer.attempted || writer.editCommitted {
		slot.terminalNativeWrite.Store(true)
	}
	ctx, cancel := context.WithTimeout(slot.ctx, bound)
	defer cancel()
	observed := slot.observation
	if err := errors.Join(ctx.Err(), observed.ctx.Err(), slot.reportDispatchError()); err != nil {
		return err
	}
	observed.written.deadline, _ = ctx.Deadline()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case slot.report <- report:
	}
	writeError, err := receiveCodexAttempt(ctx, observed.written.result)
	return errors.Join(writeError, err)
}
