package broker

import (
	"context"
	"encoding/json"
	"errors"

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
func ServeWindowsPipe(ctx context.Context, cfg WindowsPipeConfig, handler WindowsPipeHandler, ready chan<- struct{}) error {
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
