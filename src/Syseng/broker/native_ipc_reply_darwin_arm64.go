//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"net"

	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func writeUnixHandlerReply(ctx context.Context, conn *net.UnixConn, handler unixHandler, caller contracts.AuthenticatedCaller, request unixRequest) {
	ctx, result := withCodexObservationWrite(ctx, request.Channel)
	writeError := errors.New("the native observation report was not written")
	defer func() { result.complete(writeError) }()

	payload, err := handler(ctx, caller, request.Payload)
	encoder := json.NewEncoder(conn)
	if err != nil || !json.Valid(payload) || result.canceledAttempt() {
		_ = encoder.Encode(unixReply{Error: "channel did not return a valid reply"})
		return
	}
	if writeError = result.prepareReply(ctx, conn); writeError != nil {
		return
	}
	writeError = encoder.Encode(unixReply{Payload: payload})
}

func withCodexObservationWrite(ctx context.Context, channel string) (context.Context, *codexObservationWrite) {
	if channel != "host.observation" {
		return ctx, nil
	}
	write := &codexObservationWrite{result: make(chan error, 1)}
	return context.WithValue(ctx, codexObservationWriteKey{}, write), write
}

func (write *codexObservationWrite) complete(err error) {
	if write != nil {
		write.result <- err
	}
}
