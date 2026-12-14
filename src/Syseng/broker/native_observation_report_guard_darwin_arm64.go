//go:build darwin && arm64

package broker

import (
	"context"
	"net"
)

func (write *codexObservationWrite) canceledAttempt() bool {
	return write != nil && write.active != nil && !write.active()
}

func (write *codexObservationWrite) prepareReply(ctx context.Context, conn *net.UnixConn) error {
	if write == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if write.deadline.IsZero() {
		return nil
	}
	return conn.SetWriteDeadline(write.deadline)
}
