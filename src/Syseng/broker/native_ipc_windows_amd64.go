package broker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"golang.org/x/sys/windows"
)

type WindowsPipeHandler func(context.Context, contracts.AuthenticatedCaller, json.RawMessage) (json.RawMessage, error)

type pipeRequest struct {
	Channel string          `json:"channel"`
	Payload json.RawMessage `json:"payload"`
}

type pipeReply struct {
	Payload json.RawMessage `json:"payload"`
}

// ServeWindowsPipe accepts one local connection. It closes ready once the ACL
// and remote-client prohibition are active. The caller owns the session context.
func ServeWindowsPipe(ctx context.Context, cfg WindowsPipeConfig, handler WindowsPipeHandler, ready chan<- struct{}) (err error) {
	if ctx == nil || handler == nil {
		return errors.New("Windows IPC requires a context and handler")
	}
	if err := cfg.validate(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	peer, err := retainPipePeer(cfg.Client)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(peer)
	pipe, err := listenWindowsPipe(ctx, cfg.Name, peer, ready)
	if err != nil {
		return err
	}
	defer pipe.Close()
	stop := context.AfterFunc(ctx, func() { pipe.Close() })
	defer stop()
	err = servePipeMessage(ctx, pipe, peer, cfg, handler)
	return errors.Join(ctx.Err(), err)
}

func servePipeMessage(ctx context.Context, pipe *os.File, peer windows.Handle, cfg WindowsPipeConfig, handler WindowsPipeHandler) error {
	reader := bufio.NewReader(pipe)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return err
	}
	var request pipeRequest
	if err := json.Unmarshal(line, &request); err != nil || request.Channel != cfg.Channel || len(request.Payload) == 0 {
		return errors.New("invalid request for enrolled Windows IPC channel")
	}
	if err := livePipePeer(peer); err != nil {
		return err
	}
	call, cancel := context.WithCancel(ctx)
	defer cancel()
	// One request per connection. EOF revokes the handler during work, and
	// confirms the client finished reading after a successful reply.
	end := make(chan error, 1)
	go func() { _, err := reader.ReadByte(); cancel(); end <- err }()
	if cfg.Channel == "engineer.workflow" {
		verified, retire := engineeradmission.WithVerifiedIngress(call, cfg.Caller, request.Payload)
		defer retire()
		call = verified
	}
	if err := call.Err(); err != nil {
		return err
	}
	result, err := handler(call, cfg.Caller, request.Payload)
	if err != nil {
		return err
	}
	if call.Err() != nil || !json.Valid(result) {
		return errors.New("no valid Windows IPC reply")
	}
	if err := json.NewEncoder(pipe).Encode(pipeReply{Payload: result}); err != nil {
		return err
	}
	select {
	case err := <-end:
		if !errors.Is(err, io.EOF) {
			return errors.New("invalid Windows IPC request termination")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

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
	if err := json.NewEncoder(pipe).Encode(pipeRequest{Channel: channel, Payload: payload}); err != nil {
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
