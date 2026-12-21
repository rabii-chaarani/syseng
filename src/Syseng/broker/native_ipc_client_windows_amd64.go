package broker

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// CallWindowsPipe verifies the live broker process supplied by the trusted
// launcher before sending the request. Neither process identity travels on the wire.
func CallWindowsPipe(ctx context.Context, name string, broker windows.Handle, channel string, payload json.RawMessage) (json.RawMessage, error) {
	if ctx == nil || !json.Valid(payload) {
		return nil, errors.New("invalid Windows IPC call")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	server, err := retainPipePeer(broker)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(server)
	pipe, err := dialWindowsPipe(name, server)
	if err != nil {
		return nil, err
	}
	defer pipe.Close()
	stop := context.AfterFunc(ctx, func() { pipe.Close() })
	defer stop()
	return exchangeWindowsPipe(ctx, pipe, pipeRequest{Channel: channel, Payload: payload})
}

func exchangeWindowsPipe(ctx context.Context, pipe *os.File, request pipeRequest) (json.RawMessage, error) {
	if err := json.NewEncoder(pipe).Encode(request); err != nil {
		return nil, errors.Join(ctx.Err(), err)
	}
	var reply pipeReply
	if err := json.NewDecoder(pipe).Decode(&reply); err != nil {
		return nil, errors.Join(ctx.Err(), err)
	}
	if len(reply.Payload) == 0 {
		return nil, errors.New("missing Windows IPC reply")
	}
	return reply.Payload, ctx.Err()
}
