//go:build darwin && arm64

package broker

import (
	"context"
	"encoding/json"
	"errors"
	"net"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type nativeSourceWriterKey struct{}

type nativeSourceWriter struct {
	checkStandalone func(context.Context) error
	deliverDesign   func(context.Context, string, []byte) error
	attested        *managedInstallation
	editCommitted   bool
	conn            *net.UnixConn
	peer            context.Context
	observer        context.Context
	invocationID    string
	attemptID       string
	attempted       bool
	confirmed       bool
	publication     gateway.SourcePublicationEvidence
}

type sourceRefusal string

func (reason sourceRefusal) Error() string { return string(reason) }

func writeUnixResponse(ctx context.Context, conn *net.UnixConn, handler unixHandler, caller contracts.AuthenticatedCaller, request unixRequest, liveSourceDispatch bool) {
	if liveSourceDispatch && request.Channel == "agent.dispatch" {
		writeUnixSourceReply(ctx, conn, handler, caller, request.Payload)
		return
	}
	writeUnixHandlerReply(ctx, conn, handler, caller, request)
}

func writeUnixSourceReply(ctx context.Context, conn *net.UnixConn, handler unixHandler, caller contracts.AuthenticatedCaller, payload json.RawMessage) {
	writer := &nativeSourceWriter{conn: conn, peer: ctx}
	_, err := handler(context.WithValue(ctx, nativeSourceWriterKey{}, writer), caller, payload)
	if writer.attempted || writer.publication.AdmittedRevision != "" {
		recordNativeSourceWrite(writer)
	}
	if writer.attempted {
		return
	}
	if ctx.Err() != nil {
		return
	}
	message := "source generation could not complete"
	if refusal, ok := errors.AsType[sourceRefusal](err); ok {
		message = refusal.Error()
	}
	_ = json.NewEncoder(conn).Encode(unixReply{Error: message})
}
