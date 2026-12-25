//go:build syseng_codebasegraph && cgo

package main

import (
	"context"
	"crypto/ed25519"
	"io"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	first "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/firstneeds"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/sourcepublication"
	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	"github.com/rabii-chaarani/syseng/src/Syseng/codexAdapter"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type n1Recipient interface {
	SendAttempt(context.Context, api.AgentAttempt) (first.N1MachReceived, error)
	SendDispatch(context.Context, api.AgentDispatch) (first.N1MachReceived, error)
	AwaitReply(context.Context) (first.N1MachReply, error)
}

func n1HostCall(ctx context.Context, client n1Recipient, s first.InstallSpec, a api.AgentAttempt) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if _, err := client.SendAttempt(ctx, a); err != nil {
		return err
	}
	_, err := n1Result(ctx, client, s, a.AttemptId)
	return err
}

func n1AdapterCall(ctx context.Context, client n1Recipient, s first.InstallSpec, id any, request api.AgentCall) (api.WorkflowReply, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	dispatch, err := n1Dispatch(s, id, request)
	if err != nil {
		return nil, err
	}
	if _, err = client.SendDispatch(ctx, dispatch); err != nil {
		return nil, first.ErrUnverified
	}
	return n1Result(ctx, client, s, dispatch.Attempt.AttemptId)
}

func n1Result(ctx context.Context, client n1Recipient, s first.InstallSpec, id string) (api.WorkflowReply, error) {
	got, err := client.AwaitReply(ctx)
	invocation := got.Proof.Scope.Exchange.InvocationId
	if err != nil || ctx.Err() != nil || invocation == "" || got.MessageID == "" || got.SessionID != first.Digest(s.Bytes()) || got.AttemptID != id || got.EffectID != sourcepublication.ReplyEffectID(invocation) {
		return nil, first.ErrUnverified
	}
	return got.Reply, nil
}

func n1ConnectRole(ctx context.Context, l pr.N1Launch, role int, secret [32]byte, key ed25519.PrivateKey, renew bool) (*first.N1MachClient, error) {
	root, err := l.InstalledRoot()
	if err != nil {
		return nil, err
	}
	pin, err := l.Pin(role, secret, false)
	if err != nil {
		return nil, err
	}
	client, err := first.DialN1Mach(pin, root, l.Spec, l.Signature, role, key, l.BrokerKey)
	if err != nil {
		return nil, err
	}
	if err = client.Hello(ctx); err != nil {
		client.Close()
		return nil, err
	}
	if renew {
		for range 2 {
			if err = client.AnswerRenewal(ctx); err != nil {
				client.Close()
				return nil, err
			}
		}
	}
	return client, nil
}

func n1ServeAdapter(ctx context.Context, stream io.ReadWriteCloser, client *first.N1MachClient, s first.InstallSpec) error {
	server, err := codexAdapter.NewN1DesignServer(ctx, func(call context.Context, id any, request api.AgentCall) (api.WorkflowReply, error) {
		return n1AdapterCall(call, client, s, id, request)
	})
	if err != nil {
		return err
	}
	return server.Run(ctx, &mcp.IOTransport{Reader: stream, Writer: stream})
}

func n1ServeHost(ctx context.Context, bridge, stream io.ReadWriteCloser, client *first.N1MachClient, s first.InstallSpec) error {
	return relayN1(ctx, bridge, stream, s, func(call context.Context, a api.AgentAttempt) error { return n1HostCall(call, client, s, a) })
}
