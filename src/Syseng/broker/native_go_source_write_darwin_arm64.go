//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"
)

func (writer *nativeSourceWriter) write(ctx context.Context, payload []byte) error {
	if writer.attempted {
		return errors.New("protected source reply was already attempted")
	}
	frame, err := json.Marshal(unixReply{Payload: json.RawMessage(payload)})
	if err != nil {
		return err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return errors.New("protected source reply has no invocation deadline")
	}
	if err := writer.conn.SetWriteDeadline(deadline); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = writer.conn.SetWriteDeadline(time.Now()) })
	defer stop()
	if err := writer.beforeWrite(ctx); err != nil {
		return err
	}
	writer.attempted = true
	n, err := writer.conn.Write(append(frame, '\n'))
	if err == nil && n != len(frame)+1 {
		err = io.ErrShortWrite
	}
	writer.confirmed = err == nil
	return err
}

func (writer *nativeSourceWriter) beforeWrite(ctx context.Context) error {
	var observerError error
	if writer.observer != nil {
		observerError = writer.observer.Err()
	}
	return errors.Join(ctx.Err(), writer.peer.Err(), observerError)
}
