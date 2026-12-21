package broker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"unicode/utf8"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	"github.com/rabii-chaarani/syseng/src/Syseng/internal/observationwire"
	"golang.org/x/sys/windows"
)

func readPipePayload(reader *bufio.Reader, channel string) (json.RawMessage, error) {
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	fields, err := observationwire.ExactJSONFields(line, "channel", "payload")
	if err != nil || !utf8.Valid(line) {
		return nil, errors.New("invalid Windows IPC envelope")
	}
	var requested string
	if err := json.Unmarshal(fields["channel"], &requested); err != nil || requested != channel {
		return nil, errors.New("request does not match enrolled Windows IPC channel")
	}
	payload := fields["payload"]
	if len(payload) == 0 || string(payload) == "null" {
		return nil, errors.New("missing Windows IPC payload")
	}
	return payload, nil
}

func servePipeMessage(ctx context.Context, pipe *os.File, peer windows.Handle, cfg WindowsPipeConfig, handler WindowsPipeHandler) error {
	reader := bufio.NewReader(pipe)
	payload, err := readPipePayload(reader, cfg.Channel)
	if err != nil {
		return err
	}
	if err := livePipePeer(peer); err != nil {
		return err
	}
	call, cancel := context.WithCancel(ctx)
	defer cancel()
	// EOF revokes the handler during work. After a successful write, wait for
	// the client to close rather than disconnecting with a reply still queued.
	end := make(chan error, 1)
	go func() { _, err := reader.ReadByte(); cancel(); end <- err }()
	result, err := cfg.dispatch(call, handler, payload)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(pipe).Encode(pipeReply{Payload: result}); err != nil {
		return err
	}
	if err := <-end; !errors.Is(err, io.EOF) {
		return errors.New("invalid Windows IPC request termination")
	}
	return nil
}

func (cfg WindowsPipeConfig) dispatch(ctx context.Context, handler WindowsPipeHandler, payload json.RawMessage) (json.RawMessage, error) {
	if cfg.Channel == "engineer.workflow" {
		verified, retire := engineeradmission.WithVerifiedIngress(ctx, cfg.Caller, payload)
		defer retire()
		ctx = verified
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result, err := handler(ctx, cfg.Caller, payload)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil || !json.Valid(result) {
		return nil, errors.New("no valid Windows IPC reply")
	}
	return result, nil
}
