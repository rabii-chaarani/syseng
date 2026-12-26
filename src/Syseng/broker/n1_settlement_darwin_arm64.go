//go:build syseng_codebasegraph && cgo

package broker

import (
	"context"
	"errors"
	"io"
	"net"
)

// An acknowledged reply and a committed edit are independent outcomes.
// A matching private handoff can survive an unconfirmed reply. It cannot
// authorize another Design invocation.
type n1ReviewTransition struct {
	retire func()
	notify func() error
}

func (stage n1ReviewTransition) finish(ctx context.Context, n *nativeNeeds, w *nativeSourceWriter, delivery error, verify func(context.Context, func() error) error) (bool, error) {
	if w == nil || !w.editCommitted {
		return false, delivery
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.spent || (n.transaction == nil) == (n.failure == nil) || ctx.Err() != nil {
		return false, errors.Join(delivery, errNeedsUnavailable)
	}
	stage.retire()
	if err := verify(ctx, stage.notify); err != nil {
		return false, errors.Join(delivery, err)
	}
	return true, delivery
}

func (b n1BrokerStart) reviewTransition(conn *net.UnixConn) n1ReviewTransition {
	return n1ReviewTransition{
		retire: func() { b.reviewOnly.Store(true) },
		notify: func() error {
			if sent, err := conn.Write([]byte{n1ReviewReady}); err != nil || sent != 1 {
				return errNeedsUnavailable
			}
			return nil
		},
	}
}

func n1ReviewDone(ctx context.Context, conn *net.UnixConn) error {
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	var extra [1]byte
	n, err := conn.Read(extra[:])
	if n == 0 && errors.Is(err, io.EOF) {
		return nil
	}
	return errors.Join(ctx.Err(), errNeedsUnavailable)
}
